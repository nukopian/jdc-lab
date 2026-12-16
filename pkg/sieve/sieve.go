package sieve

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/sections"
	isieve "github.com/nukopian/jdc-lab/internal/sieve"
)

// A Classifier places the lines the sieve's rules leave: for each text,
// read with its heading, it gives the kinds the sieve knows, likeliest
// first. It is passed in, so the sieve stays plain Go; pkg/sieve/onnx
// has one, run by ONNX Runtime.
type Classifier interface {
	Rank(ctx context.Context, headings, texts []string) ([][]string, error)
	// ID names the classifier's model for the version stamp: it must
	// change whenever the model does, as a checksum of it would.
	ID() string
}

// Options say how a sieve is built. The zero value is a sieve on rules
// alone.
type Options struct {
	// Classifier, if set, places what the rules leave; without it,
	// those lines are uncategorised.
	Classifier Classifier
	// Learned, if set, are the headings learned from the classifier's
	// labels, as their file has them: a heading's key, a tab and its
	// kind, a line each. The sieve places the lines under them before
	// the classifier is asked.
	Learned []byte
	// Places, if set, are the names of places the sieve knows, a line
	// each, as a run's ads' locations give them: a lone line naming
	// one atop an ad is read as the job's location, and placed in the
	// details. Without them, it knows only each ad's own locations.
	Places []byte
	// Cache, if set, keeps the classifier's verdicts and ads' results,
	// for the sieve to look up before it works them out again; without
	// it, it works out each anew. It doesn't change any answer, so it
	// isn't in the version stamp.
	Cache Cache
	// Logger takes the sieve's warnings; nil means slog.Default().
	Logger *slog.Logger
}

// A Sieve places ads' lines, as its options say. It is safe for use by
// several goroutines at once, if its classifier is.
type Sieve struct {
	o       Options
	learned map[string]sections.Kind
	places  chunk.Places
	version string
	// platform is the operating system and architecture the sieve runs
	// on, as Go names them: "linux/arm64".
	platform string
	lookups  metric.Int64Counter // the cache's, by kind and hit
	warned   atomic.Int64        // when a cache's failure was last logged, in Unix seconds
}

// New builds a sieve from its options, or says why it can't.
func New(o Options) (*Sieve, error) {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	s := &Sieve{o: o, places: chunk.Places{}, platform: runtime.GOOS + "/" + runtime.GOARCH} // places empty, not nil: never the lab's process-wide places
	// The platform is in the stamp, as the same quantised classifier can
	// rank a line differently on another CPU: an answer, or one kept in a
	// cache, names where it was made.
	stamp := []string{"sieve " + version(), "platform " + s.platform}
	if o.Learned != nil {
		m, err := isieve.ReadLearned(bytes.NewReader(o.Learned))
		if err != nil {
			return nil, ArtefactMissing.Wrap(err, "Options.Learned", err)
		}
		s.learned = m
		sum := sha256.Sum256(o.Learned)
		stamp = append(stamp, "learned sha256:"+hex.EncodeToString(sum[:6]))
	}
	if o.Places != nil {
		s.places = chunk.NewPlaces(strings.Split(string(o.Places), "\n"))
		sum := sha256.Sum256(o.Places)
		stamp = append(stamp, "places sha256:"+hex.EncodeToString(sum[:6]))
	}
	if o.Classifier != nil {
		stamp = append(stamp, "classifier "+o.Classifier.ID())
	} else {
		d := NoClassifier.With()
		o.Logger.Warn(d.Message, "code", d.Code.String())
	}
	s.version = strings.Join(stamp, "; ")
	// The API's own meter can't fail; an SDK's failure gives a no-op.
	s.lookups, _ = otel.Meter(scope).Int64Counter("sieve.cache.lookups",
		metric.WithDescription("Lookups in the cache, by kind (verdict, ad) and whether each was a hit"))
	return s, nil
}

// version is buildVersion, worked out once.
var version = sync.OnceValue(buildVersion)

// Version is the stamp every answer of the sieve carries: the sieve's
// version, the platform it runs on, and the learned headings', the
// places' and the classifier's, if it has them. The same ad and the same
// stamp always give the same answer.
func (s *Sieve) Version() string { return s.version }

// The modules whose code shapes the sieve's answers.
const (
	modSieve   = "github.com/nukopian/jdc-lab"
	modGrammar = "github.com/nukopian/grammar"
	modScalar  = "github.com/nukopian/scalar"
)

// buildVersion names the code the sieve runs: its module's version,
// and grammar's and scalar's, as the build has them. Where one isn't a
// version a release can be told by, as in a build with uncommitted
// changes, a workspace's, a replacement's, or one go run or go test
// made, it adds the checksum of the program itself, so that the stamp
// changes whenever the code might have.
func buildVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "devel; build " + programSum()
	}
	versions := map[string]string{}
	if bi.Main.Path == modSieve {
		versions[modSieve] = bi.Main.Version
	}
	for _, d := range bi.Deps {
		if d.Replace != nil {
			d = d.Replace
		}
		versions[d.Path] = d.Version
	}
	var parts []string
	exact := true
	for _, m := range []struct{ name, path string }{{"", modSieve}, {"grammar ", modGrammar}, {"scalar ", modScalar}} {
		v := versions[m.path]
		if v == "" || v == "(devel)" || strings.Contains(v, "+dirty") {
			exact = false
			v = cmp.Or(v, "(devel)")
		}
		parts = append(parts, m.name+v)
	}
	if !exact {
		parts = append(parts, "build "+programSum())
	}
	return strings.Join(parts, "; ")
}

// programSum is the checksum of the program running, or "unknown".
func programSum() string {
	path, err := os.Executable()
	if err != nil {
		return "unknown"
	}
	f, err := os.Open(path)
	if err != nil {
		return "unknown"
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "unknown"
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)[:6])
}

const scope = "github.com/nukopian/jdc-lab/pkg/sieve"

var tracer = otel.Tracer(scope)

// Parse places a batch of ads' lines, and gives each ad's status and
// the artefacts asked for. Its error is a request that can't be read as
// it stands, InvalidRequest; an ad that fails, or isn't reached before
// ctx ends, has its own status, and the others are unaffected.
func (s *Sieve) Parse(ctx context.Context, r Request) (Result, error) {
	ctx, span := tracer.Start(ctx, "sieve.Parse")
	defer span.End()
	span.SetAttributes(attribute.Int("sieve.ads", len(r.Ads)), attribute.String("sieve.version", s.version))
	if err := check(r); err != nil {
		span.SetStatus(codes.Error, err.Error())
		return Result{}, err
	}
	res := Result{Version: s.version, Ads: make([]AdResult, len(r.Ads))}
	if err := ctx.Err(); err != nil {
		for i, a := range r.Ads {
			res.Ads[i] = notReached(ctx, a.ID)
		}
		return res, nil
	}
	// The ads the cache has are answered from it; the rest are placed,
	// with every artefact if they're to be cached, and then cut to
	// those wanted.
	var miss []Ad
	var at []int
	for i, a := range r.Ads {
		if ar, ok := s.cachedAd(ctx, a); ok {
			res.Ads[i] = only(ar, r.Want)
			continue
		}
		miss = append(miss, a)
		at = append(at, i)
	}
	want := r.Want
	if s.o.Cache != nil {
		want = Artefacts
	}
	if len(miss) > 0 {
		for j, ar := range s.parse(ctx, span, miss, want) {
			s.cacheAd(ctx, miss[j], ar)
			res.Ads[at[j]] = only(ar, r.Want)
		}
	}
	n := map[Status]int{}
	for _, a := range res.Ads {
		n[a.Status]++
	}
	span.SetAttributes(attribute.Int("sieve.ok", n[OK]), attribute.Int("sieve.failed", n[Failed]),
		attribute.Int("sieve.not_reached", n[NotReached]))
	return res, nil
}

// parse places the ads, giving each its result with the artefacts
// wanted.
func (s *Sieve) parse(ctx context.Context, span trace.Span, as []Ad, want []Artefact) []AdResult {
	out := make([]AdResult, len(as))
	cas, err := s.place(ctx, as)
	d, _ := errors.AsType[*Diagnostic](err)
	switch {
	case err == nil:
		for i, ca := range cas {
			out[i] = result(ca, want)
		}
	case ctx.Err() != nil:
		for i, a := range as {
			out[i] = notReached(ctx, a.ID)
		}
	case d != nil && d.Code == PanicRecovered:
		// One ad may have panicked: place each alone, so that only it
		// fails.
		for i, a := range as {
			out[i] = s.alone(ctx, a, want)
		}
	default:
		// The classifier failed: the sieve's fault, not the ads'.
		span.SetStatus(codes.Error, err.Error())
		for i, a := range as {
			out[i] = failed(a.ID, Failed, d)
		}
	}
	return out
}

// check says whether a request can be read as it stands.
func check(r Request) error {
	if len(r.Ads) == 0 {
		return InvalidRequest.With("no ads")
	}
	if len(r.Want) == 0 {
		return InvalidRequest.With("no artefacts wanted")
	}
	for _, w := range r.Want {
		if !slices.Contains(Artefacts, w) {
			return InvalidRequest.With(fmt.Sprintf("no artefact %q", w))
		}
	}
	for i, a := range r.Ads {
		if a.ID == "" {
			return InvalidRequest.With(fmt.Sprintf("ad %d has no id", i))
		}
	}
	return nil
}

// alone places one ad by itself, giving its result, a failure if it
// fails or panics, or NotReached if ctx is done.
func (s *Sieve) alone(ctx context.Context, a Ad, want []Artefact) AdResult {
	if ctx.Err() != nil {
		return notReached(ctx, a.ID)
	}
	cas, err := s.place(ctx, []Ad{a})
	switch {
	case err == nil:
		return result(cas[0], want)
	case ctx.Err() != nil:
		return notReached(ctx, a.ID)
	default:
		d, _ := errors.AsType[*Diagnostic](err)
		return failed(a.ID, Failed, d)
	}
}

// place places the ads' lines together, so that the classifier is
// asked of all their lines left at once. Its error is a diagnostic: a
// panic is a PanicRecovered, logged with its stack, and the
// classifier's failure an InternalError.
func (s *Sieve) place(ctx context.Context, as []Ad) (out []chunk.Ad, err error) {
	id := as[0].ID
	if len(as) > 1 {
		id = fmt.Sprintf("%s and %d more", id, len(as)-1)
	}
	defer func() {
		if p := recover(); p != nil {
			d := PanicRecovered.With(id, p)
			s.o.Logger.Error(d.Message, "code", d.Code.String(), "stack", string(debug.Stack()))
			err = d
		}
	}()
	o := isieve.Options{Learned: s.learned, Places: s.places}
	if s.o.Classifier != nil {
		o.Classify = func(headings, texts []string) ([][]string, error) {
			return s.rank(ctx, headings, texts)
		}
	}
	ids := make([]string, len(as))
	ss := make([]isieve.Sectioned, len(as))
	for i, a := range as {
		ad := ads.Ad{ID: a.ID, Title: a.Title, HTML: a.HTML}
		if len(a.Locations) > 0 {
			ad.Location = &a.Locations[0]
		}
		if len(a.Locations) > 1 {
			ad.LocationCanonical = &a.Locations[1]
		}
		ids[i] = a.ID
		ss[i] = isieve.Sectioned{Title: a.Title, Sections: chunk.SectionsOf(ad)}
	}
	out, err = o.ManyAds(ids, ss)
	if err != nil {
		return nil, InternalError.Wrap(err, id, err)
	}
	return out, nil
}

// useOf is the lab's use of a chunk on the wire: "leave out" has a
// space, awkward where a client names the values, so it is leave_out
// here (2026-0114's D4), and the lab's runs and pages keep theirs.
func useOf(u string) Use {
	if u == chunk.LeaveOut {
		return LeaveOut
	}
	return Use(u)
}

// notReached is the result of an ad ctx ended before it was placed:
// SIV504E if its deadline came, and SIV499I if it was cancelled, as
// when the caller has gone (2026-0114's D2).
func notReached(ctx context.Context, id string) AdResult {
	cause := context.Cause(ctx)
	if errors.Is(cause, context.DeadlineExceeded) {
		return failed(id, NotReached, DeadlineReached.Wrap(cause, id))
	}
	return failed(id, NotReached, CallerGone.Wrap(cause, id))
}

func failed(id string, st Status, d *Diagnostic) AdResult {
	return AdResult{ID: id, Status: st, Code: d.Code.String(), Message: d.Message}
}

// result is an ad's result, with the artefacts wanted, or Unparseable
// if it has no text to place.
func result(ca chunk.Ad, want []Artefact) AdResult {
	if len(ca.Chunks) == 0 {
		return failed(ca.ID, Failed, Unparseable.With(ca.ID))
	}
	r := AdResult{ID: ca.ID, Status: OK}
	for _, w := range Artefacts {
		if !slices.Contains(want, w) {
			continue
		}
		switch w {
		case Text:
			ps := make([]string, 0, len(ca.Normalised))
			for _, p := range ca.Normalised {
				ps = append(ps, p.Text)
			}
			r.Text = strings.Join(ps, "\n\n")
		case Chunks:
			r.Totals = &Totals{Tokens: ca.Tokens, Embedded: ca.Embedded, Unmapped: ca.Unclassified}
			for _, c := range ca.Chunks {
				pc := Chunk{Kind: string(c.Kind), Heading: c.Heading, PlacedBy: c.PlacedBy, Use: useOf(c.Use),
					Text: c.Text, Unmapped: c.Unmapped, Tokens: c.Tokens}
				for _, f := range c.Fields {
					pc.Fields = append(pc.Fields, Field{Label: f.Label, Value: f.Value})
				}
				for _, f := range c.Facts {
					pc.Facts = append(pc.Facts, Fact{Kind: f.Kind, Text: f.Text, Values: f.Values})
				}
				r.Chunks = append(r.Chunks, pc)
			}
		case Facts:
			for _, c := range ca.Chunks {
				for _, f := range c.Facts {
					r.Facts = append(r.Facts, Fact{Kind: f.Kind, Text: f.Text, Values: f.Values})
				}
			}
		}
	}
	return r
}
