// Package server serves a sieve over HTTP: an http.Handler that a
// program mounts, as sieved does, or a deployer's own program, with its
// own telemetry and settings, without a fork.
//
//	POST /v1/parse   a sieve.Request in, a sieve.Result out
//	GET  /health     204 while the process lives
//	GET  /v1/ready   200 once ready, 503 before then and once stopping
//	GET  /           a page to try it, if Options.Try is set
//
// A request that fails whole answers with its code's HTTP status and a
// JSON body, {"code": "SIV400E", "message": "…"}; a batch that was read
// answers 200, with a status for each ad, so that one bad ad, or a
// deadline reached part way, doesn't fail the others.
//
// The server sheds load rather than queueing it: past MaxInFlight
// requests at once, a request waits at most Wait for a slot, never past
// its deadline, then answers 503, SIV503E, with Retry-After. Each
// request's work stops at the earlier of the server's Deadline and the
// caller going away.
//
// It traces and counts through OpenTelemetry's API alone, which does
// nothing until the program installs the SDK; a caller's traceparent
// header joins its spans to the caller's trace. Nothing it logs or
// records holds an ad's text.
package server

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/nukopian/jdc-lab/pkg/sieve"
)

// Options say how a Server runs. A zero field takes its default, as
// Defaults gives it. None of them changes what the sieve answers, so
// none is in the version stamp.
type Options struct {
	// MaxInFlight is how many requests are worked on at once: by
	// default runtime.GOMAXPROCS(0), which follows a container's share
	// of CPU.
	MaxInFlight int
	// Wait is the longest a request waits for a slot before it is shed:
	// by default 100 ms.
	Wait time.Duration
	// Deadline is the longest a request is worked on: by default 2 s.
	Deadline time.Duration
	// MaxAds is the most ads a batch may hold: by default 50.
	MaxAds int
	// MaxAdChars is the most characters an ad's title, description and
	// locations may hold together: by default 100,000.
	MaxAdChars int
	// MaxBody is the most bytes a request's body may hold: by default
	// 8 MiB.
	MaxBody int64
	// Try serves a page at / to paste an ad and see what /v1/parse
	// gives for it.
	Try bool
	// Logger takes the server's logs; nil means slog.Default().
	Logger *slog.Logger
}

// Defaults are the options a zero field takes.
func Defaults() Options {
	return Options{
		MaxInFlight: runtime.GOMAXPROCS(0),
		Wait:        100 * time.Millisecond,
		Deadline:    2 * time.Second,
		MaxAds:      50,
		MaxAdChars:  100_000,
		MaxBody:     8 << 20,
	}
}

// withDefaults gives o with each zero field its default.
func (o Options) withDefaults() Options {
	d := Defaults()
	if o.MaxInFlight <= 0 {
		o.MaxInFlight = d.MaxInFlight
	}
	if o.Wait <= 0 {
		o.Wait = d.Wait
	}
	if o.Deadline <= 0 {
		o.Deadline = d.Deadline
	}
	if o.MaxAds <= 0 {
		o.MaxAds = d.MaxAds
	}
	if o.MaxAdChars <= 0 {
		o.MaxAdChars = d.MaxAdChars
	}
	if o.MaxBody <= 0 {
		o.MaxBody = d.MaxBody
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return o
}

// A Server is the sieve's HTTP handler. It isn't ready until SetReady
// says so: until then, /v1/ready and /v1/parse answer 503. Once
// Stopping is called, /v1/ready answers 503, but /v1/parse goes on.
type Server struct {
	s     *sieve.Sieve
	o     Options
	slots chan struct{} // a token for each request in progress
	state atomic.Value  // why it isn't ready, "" once it is
	stop  atomic.Bool   // stopping: not ready, but still taking work
	mux   *http.ServeMux
	allow map[string]string // each path's methods, for a 405's Allow

	requests metric.Int64Counter
	ads      metric.Int64Counter
	duration metric.Float64Histogram
}

const scope = "github.com/nukopian/jdc-lab/pkg/sieve/server"

var tracer = otel.Tracer(scope)

// New gives a server for the sieve s, not yet ready.
func New(s *sieve.Sieve, o Options) *Server {
	o = o.withDefaults()
	h := &Server{s: s, o: o, slots: make(chan struct{}, o.MaxInFlight), mux: http.NewServeMux(),
		allow: map[string]string{"/v1/parse": "POST", "/health": "GET, HEAD", "/v1/ready": "GET, HEAD"}}
	h.state.Store("starting")
	m := otel.Meter(scope)
	// The instruments can't fail with the API's own meter; an SDK's
	// failure gives a no-op instrument, which is what we'd want.
	h.requests, _ = m.Int64Counter("sieve.requests", metric.WithDescription("Requests to /v1/parse, by code: none for 200"))
	h.ads, _ = m.Int64Counter("sieve.ads", metric.WithDescription("Ads answered, by status"))
	h.duration, _ = m.Float64Histogram("sieve.request.duration", metric.WithUnit("s"),
		metric.WithDescription("Time to answer /v1/parse, shed requests included"))
	h.mux.HandleFunc("POST /v1/parse", h.parse)
	h.mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	h.mux.HandleFunc("GET /v1/ready", h.ready)
	if o.Try {
		h.allow["/"] = "GET, HEAD"
		h.mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(tryPage)
		})
	}
	return h
}

// SetReady marks the server ready, or not; why, if it isn't, is said
// in the answers to /v1/ready and /v1/parse, as "stopping".
func (h *Server) SetReady(ready bool, why string) {
	if ready {
		why = ""
	} else if why == "" {
		why = "not ready"
	}
	h.state.Store(why)
}

// Stopping marks the server stopping: /v1/ready answers 503, so a load
// balancer stops sending it work, but /v1/parse takes what it is still
// sent, until the program shuts its http.Server down.
func (h *Server) Stopping() { h.stop.Store(true) }

// notReady says why the server isn't ready, or "" if it is.
func (h *Server) notReady() string { return h.state.Load().(string) }

// ServeHTTP serves the routes; a path it hasn't, or a method a path
// doesn't take, is answered with a code, as every failure is, rather
// than ServeMux's plain text.
func (h *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if _, pattern := h.mux.Handler(r); pattern != "" {
		h.mux.ServeHTTP(w, r)
		return
	}
	if allow, ok := h.allow[r.URL.Path]; ok {
		w.Header().Set("Allow", allow)
		writeError(w, sieve.MethodNotAllowed.With(r.URL.Path, allow, r.Method))
		return
	}
	writeError(w, sieve.NotFound.With(r.URL.Path))
}

func (h *Server) ready(w http.ResponseWriter, _ *http.Request) {
	why := h.notReady()
	if why == "" && h.stop.Load() {
		why = "stopping"
	}
	if why != "" {
		writeError(w, sieve.NotReady.With(why))
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Version string `json:"version"`
	}{h.s.Version()})
}

func (h *Server) parse(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
	ctx, span := tracer.Start(ctx, "POST /v1/parse", trace.WithSpanKind(trace.SpanKindServer))
	defer span.End()
	ctx, cancel := context.WithTimeout(ctx, h.o.Deadline)
	defer cancel()

	res, d := h.serve(ctx, w, r)
	code := ""
	if d != nil {
		code = d.Code.String()
		span.SetStatus(codes.Error, d.Error())
		if d.Code.Status != 0 {
			writeError(w, d)
		}
		h.log(ctx, d, slog.Duration("took", time.Since(start)))
	} else {
		n := map[sieve.Status]int{}
		for _, a := range res.Ads {
			n[a.Status]++
		}
		for st, k := range n {
			h.ads.Add(ctx, int64(k), metric.WithAttributes(attribute.String("sieve.status", string(st))))
		}
		writeJSON(w, http.StatusOK, res)
		ok := sieve.Parsed.With(len(res.Ads), n[sieve.OK], n[sieve.Failed], n[sieve.NotReached], time.Since(start).Round(time.Millisecond))
		h.log(ctx, ok, slog.String("version", res.Version))
	}
	h.requests.Add(ctx, 1, metric.WithAttributes(attribute.String("sieve.code", code)))
	h.duration.Record(ctx, time.Since(start).Seconds())
}

// serve reads and places a request, giving its result, or the
// diagnostic it failed whole with.
func (h *Server) serve(ctx context.Context, w http.ResponseWriter, r *http.Request) (sieve.Result, *sieve.Diagnostic) {
	if why := h.notReady(); why != "" {
		return sieve.Result{}, sieve.NotReady.With(why)
	}
	release, d := h.slot(ctx)
	if d != nil {
		w.Header().Set("Retry-After", "1")
		return sieve.Result{}, d
	}
	defer release()

	// The body is read within the deadline too, so a caller sending it
	// slowly holds its slot no longer than any other request would.
	// Once it is read whole, the deadline goes, for the connection's
	// next request; while it isn't, it stays, so that the server gives up
	// on the rest of a slow body at once, and the answer goes out.
	rc := http.NewResponseController(w)
	if dl, ok := ctx.Deadline(); ok {
		_ = rc.SetReadDeadline(dl) // not supported by every ResponseWriter, as a test's recorder
	}
	var req sieve.Request
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, h.o.MaxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return sieve.Result{}, sieve.BodyTooLarge.Wrap(err, h.o.MaxBody)
		}
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return sieve.Result{}, sieve.BodyTimedOut.Wrap(err, h.o.Deadline)
		}
		return sieve.Result{}, sieve.InvalidRequest.Wrap(err, "the body isn't a request: "+err.Error())
	}
	if dec.More() {
		return sieve.Result{}, sieve.InvalidRequest.With("the body holds more than one request")
	}
	_ = rc.SetReadDeadline(time.Time{})
	if len(req.Ads) > h.o.MaxAds {
		return sieve.Result{}, sieve.InvalidRequest.With(fmt.Sprintf("%d ads, more than the %d a batch may hold", len(req.Ads), h.o.MaxAds))
	}
	for _, a := range req.Ads {
		n := utf8.RuneCountInString(a.Title) + utf8.RuneCountInString(a.HTML)
		for _, l := range a.Locations {
			n += utf8.RuneCountInString(l)
		}
		if n > h.o.MaxAdChars {
			return sieve.Result{}, sieve.InvalidRequest.With(fmt.Sprintf("ad %s has %d characters, more than the %d an ad may hold", a.ID, n, h.o.MaxAdChars))
		}
	}
	res, err := h.s.Parse(ctx, req)
	if err != nil {
		d, ok := errors.AsType[*sieve.Diagnostic](err)
		if !ok {
			d = sieve.InternalError.Wrap(err, batch(req), err)
		}
		return sieve.Result{}, d
	}
	if ctx.Err() != nil && errors.Is(context.Cause(ctx), context.Canceled) {
		// The caller has gone: no one is left to answer.
		return sieve.Result{}, sieve.CallerGone.With(batch(req))
	}
	return res, nil
}

// batch names a request's ads as the sieve's messages do: "7", or "7
// and 49 more".
func batch(r sieve.Request) string {
	if len(r.Ads) > 1 {
		return fmt.Sprintf("%s and %d more", r.Ads[0].ID, len(r.Ads)-1)
	}
	return r.Ads[0].ID
}

// slot waits for a slot to work on a request in, giving the func that
// releases it, or SIV503E once Wait has passed, or ctx has ended,
// without one.
func (h *Server) slot(ctx context.Context) (release func(), d *sieve.Diagnostic) {
	release = func() { <-h.slots }
	select {
	case h.slots <- struct{}{}:
		return release, nil
	default:
	}
	t := time.NewTimer(h.o.Wait)
	defer t.Stop()
	select {
	case h.slots <- struct{}{}:
		return release, nil
	case <-t.C:
	case <-ctx.Done():
	}
	return nil, sieve.Busy.With(h.o.MaxInFlight)
}

// log logs a diagnostic, at the level its severity calls for, with its
// code and the trace it was part of.
func (h *Server) log(ctx context.Context, d *sieve.Diagnostic, attrs ...slog.Attr) {
	level := slog.LevelInfo
	switch d.Code.Severity {
	case sieve.Warning, sieve.Error:
		level = slog.LevelWarn
	case sieve.Severe, sieve.Terminating:
		level = slog.LevelError
	}
	attrs = append(attrs, slog.String("code", d.Code.String()))
	if sc := trace.SpanContextFromContext(ctx); sc.HasTraceID() {
		attrs = append(attrs, slog.String("trace_id", sc.TraceID().String()))
	}
	h.o.Logger.LogAttrs(ctx, level, d.Message, attrs...)
}

// An Error is the body of an answer that failed whole.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, d *sieve.Diagnostic) {
	writeJSON(w, d.Code.Status, Error{d.Code.String(), d.Message})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(b.Len()))
	w.WriteHeader(status)
	_, _ = w.Write(b.Bytes())
}

//go:embed try.html
var tryPage []byte
