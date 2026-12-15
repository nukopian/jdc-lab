// Command sieved serves the sieve over HTTP (see pkg/sieve/server):
// POST /v1/parse places a batch of ads' lines, and gives back the
// artefacts asked for; GET /health and GET /v1/ready say whether it
// lives, and whether it takes work.
//
//	sieved [-listen HOST:PORT] [-classifier DIR] [-learned FILE] [-places FILE] [-threads N]
//	       [-max-in-flight N] [-wait D] [-deadline D] [-max-ads N]
//	       [-max-ad-chars N] [-max-body BYTES] [-cache-size MiB] [-grace D] [-drain D] [-try]
//
// Each flag has an environment variable of the same meaning, as
// SIEVE_LISTEN for -listen: flags as the lab's commands take them,
// variables as container platforms set them. A flag given wins over its
// variable. Started bare, it listens on 127.0.0.1:8080, and places lines
// by rules alone; a container sets SIEVE_LISTEN=0.0.0.0:8080, and mounts
// the classifier, learned headings and places read-only. The places are
// names of places, a line each, as `chunk -places` writes a run's: with
// them, a lone line naming one atop an ad is read as its location.
//
// It keeps the classifier's verdicts and ads' results in memory, up to
// -cache-size MiB, 256 by default, so a line or an ad it has seen
// before isn't worked out again; the answers are the same either way.
// With a cache, it limits Go's heap softly to the cache's size and 128
// MiB more, unless GOMEMLIMIT sets a limit of its own.
//
// It starts not ready: it loads the classifier and learned headings,
// checked against their manifests, starts listening, places an ad of
// its own to warm up, then says it is ready. On SIGINT or SIGTERM it
// says it isn't, goes on taking work for -grace, so that a load
// balancer has time to stop sending it any, then finishes the requests
// in progress for up to -drain, and frees the classifier. A second
// signal stops it at once.
//
// Its logs are JSON, each with its SIV code (docs/DIAGNOSTICS.md).
// With an OTEL_EXPORTER_OTLP_ENDPOINT, or the traces' or metrics' own,
// it sends traces and metrics by OTLP over HTTP, configured by the
// standard OTEL_* variables; without one, it sends nothing.
//
// From the lab's folder, with the classifier:
//
//	go run ./cmd/chunk -places > data/runs/latest/places.txt
//	go run ./cmd/sieved -classifier models/classifier-minilm-l6-six -learned data/learned/headings.txt -places data/runs/latest/places.txt -try
//
// then open http://127.0.0.1:8080/, or ask it:
//
//	curl -d '{"ads": [{"id": "1", "title": "Chef", "html": "<p>We cook for 200 covers.</p>"}], "want": ["text"]}' http://127.0.0.1:8080/v1/parse
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/nukopian/jdc-lab/pkg/sieve"
	"github.com/nukopian/jdc-lab/pkg/sieve/onnx"
	"github.com/nukopian/jdc-lab/pkg/sieve/server"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		stop() // a second signal stops it at once
	}()
	if err := run(ctx, os.Args[1:], os.Getenv, os.Stderr, load, nil); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		os.Exit(1)
	}
}

// settings are sieved's, from its flags and environment.
type settings struct {
	listen, classifier, learned, places string
	threads, cacheSize                  int
	grace, drain                        time.Duration
	server                              server.Options
}

// parse reads the settings from args, and from the environment, by
// getenv, where a flag isn't given.
func parse(args []string, getenv func(string) string, stderr io.Writer) (settings, error) {
	d := server.Defaults()
	var s settings
	fs := flag.NewFlagSet("sieved", flag.ContinueOnError)
	fs.SetOutput(stderr)
	vars := map[string]string{} // each flag's variable
	str := func(p *string, name, env, def, usage string) {
		fs.StringVar(p, name, def, usage+" ($"+env+")")
		vars[name] = env
	}
	num := func(p *int, name, env string, def int, usage string) {
		fs.IntVar(p, name, def, usage+" ($"+env+")")
		vars[name] = env
	}
	dur := func(p *time.Duration, name, env string, def time.Duration, usage string) {
		fs.DurationVar(p, name, def, usage+" ($"+env+")")
		vars[name] = env
	}
	str(&s.listen, "listen", "SIEVE_LISTEN", "127.0.0.1:8080", "where to listen")
	str(&s.classifier, "classifier", onnx.EnvClassifier, "", "the classifier's folder, with its SHA256SUMS; none, rules alone")
	str(&s.learned, "learned", onnx.EnvLearned, "", "the learned headings' file; none, without them")
	str(&s.places, "places", onnx.EnvPlaces, "", "the places' file, a name a line; none, each ad's own locations alone")
	num(&s.threads, "threads", onnx.EnvThreads, 0, "threads the classifier runs on; 0, one a core")
	num(&s.server.MaxInFlight, "max-in-flight", "SIEVE_MAX_IN_FLIGHT", d.MaxInFlight, "requests worked on at once")
	dur(&s.server.Wait, "wait", "SIEVE_WAIT", d.Wait, "the longest a request waits for a slot before it is shed")
	dur(&s.server.Deadline, "deadline", "SIEVE_DEADLINE", d.Deadline, "the longest a request is worked on")
	num(&s.server.MaxAds, "max-ads", "SIEVE_MAX_ADS", d.MaxAds, "the most ads a batch may hold")
	num(&s.server.MaxAdChars, "max-ad-chars", "SIEVE_MAX_AD_CHARS", d.MaxAdChars, "the most characters an ad may hold")
	fs.Int64Var(&s.server.MaxBody, "max-body", d.MaxBody, "the most bytes a request's body may hold ($SIEVE_MAX_BODY)")
	vars["max-body"] = "SIEVE_MAX_BODY"
	num(&s.cacheSize, "cache-size", "SIEVE_CACHE_SIZE", 256, "MiB of memory to keep the classifier's verdicts and ads' results in, with Go's heap limited to it and 128 more unless $GOMEMLIMIT is set; 0, none")
	dur(&s.grace, "grace", "SIEVE_GRACE", 0, "how long to go on taking work, not ready, after a signal to stop")
	dur(&s.drain, "drain", "SIEVE_DRAIN", 10*time.Second, "the longest to finish the requests in progress when stopping")
	fs.BoolVar(&s.server.Try, "try", false, "serve a page at / to paste an ad and try it ($SIEVE_TRY)")
	vars["try"] = "SIEVE_TRY"

	// Each variable set is a flag's value, unless the flag is given.
	for name, env := range vars {
		if v := getenv(env); v != "" {
			if err := fs.Set(name, v); err != nil {
				return s, sieve.InvalidSetting.Wrap(err, env, v, err)
			}
		}
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return s, err
		}
		return s, sieve.InvalidSetting.Wrap(err, "flags", strings.Join(args, " "), err)
	}
	if fs.NArg() > 0 {
		return s, sieve.InvalidSetting.With("argument", fs.Arg(0), "sieved takes flags alone")
	}
	for _, c := range []struct {
		name string
		bad  bool
	}{
		{"threads", s.threads < 0},
		{"cache-size", s.cacheSize < 0},
		{"max-in-flight", s.server.MaxInFlight < 1},
		{"wait", s.server.Wait <= 0},
		{"deadline", s.server.Deadline <= 0},
		{"max-ads", s.server.MaxAds < 1},
		{"max-ad-chars", s.server.MaxAdChars < 1},
		{"max-body", s.server.MaxBody < 1},
		{"grace", s.grace < 0},
		{"drain", s.drain < s.server.Deadline},
	} {
		if c.bad {
			why := "want more than zero"
			if c.name == "grace" || c.name == "cache-size" || c.name == "threads" {
				why = "want zero or more"
			}
			if c.name == "drain" {
				why = "want no less than -deadline, " + s.server.Deadline.String()
			}
			return s, sieve.InvalidSetting.With(c.name, fs.Lookup(c.name).Value.String(), why)
		}
	}
	return s, nil
}

// A loader gives the sieve's options as the settings name them, and a
// func to free what they hold once the sieve is done with.
type loader func(settings) (sieve.Options, func() error, error)

// load loads the classifier, the learned headings and the places, if
// the settings name them, the classifier checked against its manifest.
func load(s settings) (o sieve.Options, done func() error, err error) {
	done = func() error { return nil }
	if s.places != "" {
		if o.Places, err = os.ReadFile(s.places); err != nil {
			return o, done, sieve.ArtefactMissing.Wrap(err, s.places, err)
		}
	}
	if s.learned != "" {
		if o.Learned, err = os.ReadFile(s.learned); err != nil {
			return o, done, sieve.ArtefactMissing.Wrap(err, s.learned, err)
		}
	}
	if s.classifier != "" {
		c, err := onnx.Load(s.classifier, onnx.Threads(s.threads))
		if err != nil {
			return o, done, err
		}
		o.Classifier, done = c, c.Close
	}
	return o, done, nil
}

// warmUp is the ad sieved places before it says it is ready: its own
// words, with a line that only the classifier can place, so that the
// classifier runs too.
var warmUp = sieve.Ad{ID: "warm-up", Title: "Warehouse Operative", HTML: "<p>We are looking for a Warehouse Operative to join our team.</p>" +
	"<p><strong>Zzyzx Corner</strong></p><p>You will pick and pack orders every day.</p>" +
	"<p><strong>Benefits</strong></p><ul><li>28 days holiday</li></ul>"}

// run runs sieved until ctx ends, then stops it cleanly. It logs what
// it does to stderr, and says where it listens to started, if not nil,
// once it does.
func run(ctx context.Context, args []string, getenv func(string) string, stderr io.Writer, load loader, started func(addr string)) error {
	log := slog.New(slog.NewJSONHandler(stderr, nil))
	logd := func(level slog.Level, d *sieve.Diagnostic, attrs ...slog.Attr) error {
		log.LogAttrs(context.Background(), level, d.Message, append(attrs, slog.String("code", d.Code.String()))...)
		return d
	}
	fail := func(err error) error {
		if d, ok := errors.AsType[*sieve.Diagnostic](err); ok {
			return logd(slog.LevelError, d)
		}
		log.Error(err.Error())
		return err
	}

	s, err := parse(args, getenv, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return fail(err)
	}
	s.server.Logger = log

	stopTelemetry, err := telemetry(ctx, getenv, log)
	if err != nil {
		return fail(err)
	}
	defer stopTelemetry()

	o, done, err := load(s)
	if err != nil {
		return fail(err)
	}
	o.Logger = log
	if s.cacheSize > 0 {
		o.Cache = sieve.NewMemoryCache(int64(s.cacheSize) << 20)
	}
	if n, ok := memoryLimit(s.cacheSize, getenv); ok {
		debug.SetMemoryLimit(n)
	}
	defer func() { done() }() // done as it is then: set to nothing once called
	sv, err := sieve.New(o)
	if err != nil {
		return fail(err)
	}

	ln, err := net.Listen("tcp", s.listen)
	if err != nil {
		return fail(sieve.CantListen.Wrap(err, s.listen, err))
	}
	h := server.New(sv, s.server)
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      s.server.Deadline + 30*time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	logd(slog.LevelInfo, sieve.Started.With(ln.Addr(), sv.Version()))
	if started != nil {
		started(ln.Addr().String())
	}

	begin := time.Now()
	res, err := sv.Parse(ctx, sieve.Request{Ads: []sieve.Ad{warmUp}, Want: sieve.Artefacts})
	if err == nil && res.Ads[0].Status != sieve.OK {
		err = fmt.Errorf("%s %s", res.Ads[0].Code, res.Ads[0].Message)
	}
	if err != nil && ctx.Err() == nil {
		srv.Close()
		return fail(sieve.WarmUpFailed.Wrap(err, err))
	}
	if ctx.Err() == nil {
		h.SetReady(true, "")
		logd(slog.LevelInfo, sieve.Ready.With(time.Since(begin).Round(time.Millisecond)))
	}

	select {
	case err := <-served:
		return fail(sieve.CantListen.Wrap(err, s.listen, err))
	case <-ctx.Done():
	}
	h.Stopping()
	logd(slog.LevelInfo, sieve.Stopping.With(context.Cause(ctx), s.grace, s.drain))
	time.Sleep(s.grace)
	drain, cancel := context.WithTimeout(context.Background(), s.drain)
	defer cancel()
	if err := srv.Shutdown(drain); err != nil {
		logd(slog.LevelWarn, sieve.ShutdownTimedOut.With(s.drain))
		srv.Close()
	}
	if err := done(); err != nil {
		logd(slog.LevelWarn, sieve.CloseFailed.Wrap(err, err))
	}
	done = func() error { return nil }
	logd(slog.LevelInfo, sieve.Stopped.With())
	return nil
}

// telemetry installs OpenTelemetry's SDK, sending traces and metrics by
// OTLP over HTTP, if an OTLP endpoint is set in the environment, and
// gives the func that flushes and stops it. With none set, it installs
// nothing, and the API stays a no-op.
// headroom is the memory, beyond the cache, that memoryLimit leaves Go's
// heap for the requests in progress. Over a full run in batches of 50,
// a limit of the cache's 256 MiB and this was no slower than none, and
// its peak was about 110 MiB lower (roadmap 2026-0116).
const headroom = 128

// memoryLimit gives the soft limit for Go's heap, the cache's size and
// headroom, if there is a cache and GOMEMLIMIT doesn't set one. Without
// it, the garbage collector lets the heap grow to about twice what it
// holds, and a full cache is held, so a 256 MiB cache would cost about
// twice that. The classifier's memory is ONNX Runtime's, outside the
// limit.
func memoryLimit(cacheSize int, getenv func(string) string) (int64, bool) {
	if cacheSize <= 0 || getenv("GOMEMLIMIT") != "" {
		return 0, false
	}
	return int64(cacheSize+headroom) << 20, true
}

func telemetry(ctx context.Context, getenv func(string) string, log *slog.Logger) (stop func(), err error) {
	stop = func() {}
	traces := getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" || getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT") != ""
	metrics := getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" || getenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT") != ""
	if !traces && !metrics {
		return stop, nil
	}
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		d := sieve.TelemetryFailed.Wrap(err, err)
		log.Warn(d.Message, "code", d.Code.String())
	}))
	// OTEL_SERVICE_NAME and OTEL_RESOURCE_ATTRIBUTES, read last, win.
	res, err := resource.New(ctx, resource.WithAttributes(attribute.String("service.name", "sieved")), resource.WithFromEnv())
	if err != nil {
		return stop, sieve.TelemetryFailed.Wrap(err, err)
	}
	var stops []func(context.Context) error
	if traces {
		exp, err := otlptracehttp.New(ctx)
		if err != nil {
			return stop, sieve.TelemetryFailed.Wrap(err, err)
		}
		tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp), sdktrace.WithResource(res))
		otel.SetTracerProvider(tp)
		stops = append(stops, tp.Shutdown)
	}
	if metrics {
		exp, err := otlpmetrichttp.New(ctx)
		if err != nil {
			return stop, sieve.TelemetryFailed.Wrap(err, err)
		}
		mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exp)), sdkmetric.WithResource(res))
		otel.SetMeterProvider(mp)
		stops = append(stops, mp.Shutdown)
	}
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, s := range stops {
			if err := s(ctx); err != nil {
				otel.Handle(err)
			}
		}
	}, nil
}
