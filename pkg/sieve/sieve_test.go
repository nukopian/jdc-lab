package sieve_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	isieve "github.com/nukopian/jdc-lab/internal/sieve"
	"github.com/nukopian/jdc-lab/pkg/sieve"
)

const html = `<p><strong>Warehouse Operative</strong></p>
<p>We are looking for a Warehouse Operative to join our busy team in Leeds.</p>
<p><strong>Responsibilities</strong></p>
<ul><li>Picking and packing orders</li><li>Loading vehicles</li></ul>
<p><strong>Requirements</strong></p>
<ul><li>A forklift licence</li></ul>
<p><strong>Benefits</strong></p>
<ul><li>£12.50 per hour</li><li>28 days holiday</li></ul>
<p>Monday to Friday, 8am to 5pm.</p>`

// quiet takes the warnings tests needn't show.
var quiet = slog.New(slog.DiscardHandler)

func ad(id string) sieve.Ad {
	return sieve.Ad{ID: id, Title: "Warehouse Operative", HTML: html}
}

func rulesAlone(t *testing.T) *sieve.Sieve {
	t.Helper()
	s, err := sieve.New(sieve.Options{Logger: quiet})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestParse(t *testing.T) {
	s := rulesAlone(t)
	res, err := s.Parse(context.Background(), sieve.Request{
		Ads:  []sieve.Ad{ad("1")},
		Want: sieve.Artefacts,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Version != s.Version() || !strings.HasPrefix(res.Version, "sieve ") {
		t.Errorf("version %q, want the sieve's, %q", res.Version, s.Version())
	}
	a := res.Ads[0]
	if a.ID != "1" || a.Status != sieve.OK || a.Code != "" {
		t.Fatalf("ad %+v, want 1 OK with no code", a)
	}
	if !strings.HasPrefix(a.Text, "Warehouse Operative\n\n") || !strings.Contains(a.Text, "forklift") {
		t.Errorf("text %q, want the title, then the job's text", a.Text)
	}
	if len(a.Chunks) == 0 || len(a.Facts) == 0 {
		t.Errorf("%d chunks and %d facts, want some of each", len(a.Chunks), len(a.Facts))
	}
}

// Only the artefacts asked for come back.
func TestParseWant(t *testing.T) {
	res, err := rulesAlone(t).Parse(context.Background(), sieve.Request{
		Ads:  []sieve.Ad{ad("1")},
		Want: []sieve.Artefact{sieve.Facts},
	})
	if err != nil {
		t.Fatal(err)
	}
	if a := res.Ads[0]; a.Text != "" || a.Chunks != nil || a.Facts == nil {
		t.Errorf("text %q, %d chunks and %d facts, want facts alone", a.Text, len(a.Chunks), len(a.Facts))
	}
}

// The library places an ad's lines as the lab's sieve does.
func TestParseAsTheLab(t *testing.T) {
	res, err := rulesAlone(t).Parse(context.Background(), sieve.Request{
		Ads:  []sieve.Ad{ad("1")},
		Want: []sieve.Artefact{sieve.Chunks},
	})
	if err != nil {
		t.Fatal(err)
	}
	want, err := isieve.Options{}.OfAd(ads.Ad{ID: "1", Title: "Warehouse Operative", HTML: html})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Ads[0].Chunks
	if len(got) != len(want.Chunks) {
		t.Fatalf("%d chunks, want the lab's %d", len(got), len(want.Chunks))
	}
	for i, c := range want.Chunks {
		use := strings.ReplaceAll(string(got[i].Use), "_", " ") // leave_out on the wire is the lab's "leave out"
		if got[i].Kind != string(c.Kind) || got[i].Text != c.Text || use != c.Use {
			t.Errorf("chunk %d: %+v, want the lab's %+v", i, got[i], c)
		}
	}
}

// The output depends only on the input and the version stamp.
func TestParseRepeatable(t *testing.T) {
	r := sieve.Request{Ads: []sieve.Ad{ad("1"), ad("2")}, Want: sieve.Artefacts}
	var out [2][]byte
	for i := range out {
		res, err := rulesAlone(t).Parse(context.Background(), r)
		if err != nil {
			t.Fatal(err)
		}
		if out[i], err = json.Marshal(res); err != nil {
			t.Fatal(err)
		}
	}
	if string(out[0]) != string(out[1]) {
		t.Error("two sieves built alike answered the same request differently")
	}
}

func TestParseInvalid(t *testing.T) {
	for name, r := range map[string]sieve.Request{
		"no ads":       {Want: sieve.Artefacts},
		"no artefacts": {Ads: []sieve.Ad{ad("1")}},
		"unknown":      {Ads: []sieve.Ad{ad("1")}, Want: []sieve.Artefact{"vectors"}},
		"no id":        {Ads: []sieve.Ad{ad("")}, Want: sieve.Artefacts},
	} {
		_, err := rulesAlone(t).Parse(context.Background(), r)
		var d *sieve.Diagnostic
		if !errors.As(err, &d) || d.Code != sieve.InvalidRequest {
			t.Errorf("%s: %v, want %v", name, err, sieve.InvalidRequest)
		}
	}
}

// An ad not reached is told by why: the deadline, SIV504E, or the
// caller gone, SIV499I (2026-0114's D2).
func TestParseDeadline(t *testing.T) {
	for _, c := range stops {
		ctx, cancel := c.ctx()
		cancel()
		res, err := rulesAlone(t).Parse(ctx, sieve.Request{Ads: []sieve.Ad{ad("1"), ad("2")}, Want: sieve.Artefacts})
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range res.Ads {
			if a.Status != sieve.NotReached || a.Code != c.code.String() {
				t.Errorf("%s: ad %s: %s %s, want not reached, %v", c.name, a.ID, a.Status, a.Code, c.code)
			}
		}
	}
}

// stops are the two ways a context ends: its deadline, and its
// cancelling, as when a caller hangs up; each cancel func ends it.
var stops = []struct {
	name string
	ctx  func() (context.Context, func())
	code sieve.Code
}{
	{"deadline", func() (context.Context, func()) {
		ctx, cancel := context.WithCancelCause(context.Background())
		return ctx, func() { cancel(context.DeadlineExceeded) }
	}, sieve.DeadlineReached},
	{"caller gone", func() (context.Context, func()) {
		return context.WithCancel(context.Background())
	}, sieve.CallerGone},
}

// classifier is a classifier that calls each line the role, unless it
// fails or panics on the ad whose text holds bad. It counts its calls.
type classifier struct {
	bad   string
	panic bool
	calls *int
}

func (c classifier) Rank(_ context.Context, _, texts []string) ([][]string, error) {
	*c.calls++
	out := make([][]string, len(texts))
	for i, t := range texts {
		if c.bad != "" && strings.Contains(t, c.bad) {
			if c.panic {
				panic("bad line")
			}
			return nil, errors.New("bad line")
		}
		out[i] = isieve.SixKinds
	}
	return out, nil
}

func (classifier) ID() string { return "test" }

func badAd() sieve.Ad {
	bad := ad("bad")
	bad.HTML = "<p>Intro line about the job here today.</p><p><strong>Zzyzx Corner</strong></p><p>We value zzyzx in all that the team does every day.</p>"
	return bad
}

// An ad that panics fails alone; the others in its batch are placed,
// and the panic's stack is logged, to be reported.
func TestParseOneBad(t *testing.T) {
	var log strings.Builder
	s, err := sieve.New(sieve.Options{Classifier: classifier{bad: "zzyzx", panic: true, calls: new(int)},
		Logger: slog.New(slog.NewTextHandler(&log, nil))})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.Version(), "classifier test") {
		t.Errorf("version %q doesn't name the classifier", s.Version())
	}
	res, err := s.Parse(context.Background(), sieve.Request{Ads: []sieve.Ad{ad("1"), badAd(), ad("2")}, Want: sieve.Artefacts})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range res.Ads {
		switch {
		case a.ID == "bad" && (a.Status != sieve.Failed || a.Code != sieve.PanicRecovered.String()):
			t.Errorf("the bad ad %s %s, want failed, %v", a.Status, a.Code, sieve.PanicRecovered)
		case a.ID != "bad" && a.Status != sieve.OK:
			t.Errorf("ad %s %s %s, want OK", a.ID, a.Status, a.Message)
		}
	}
	if !strings.Contains(log.String(), sieve.PanicRecovered.String()) || !strings.Contains(log.String(), "goroutine") {
		t.Errorf("the panic's code and stack not logged: %q", log.String())
	}
}

// A classifier that fails fails the batch, as the sieve's fault, not
// the ads': it isn't asked again of each ad alone.
func TestParseClassifierFails(t *testing.T) {
	calls := 0
	s, err := sieve.New(sieve.Options{Classifier: classifier{bad: "zzyzx", calls: &calls}})
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.Parse(context.Background(), sieve.Request{Ads: []sieve.Ad{ad("1"), badAd(), ad("2")}, Want: sieve.Artefacts})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range res.Ads {
		if a.Status != sieve.Failed || a.Code != sieve.InternalError.String() {
			t.Errorf("ad %s %s %s, want failed, %v", a.ID, a.Status, a.Code, sieve.InternalError)
		}
	}
	if calls != 1 {
		t.Errorf("the classifier asked %d times, want once", calls)
	}
}

// The stamp names what shapes the answers: the sieve's version and its
// grammar's and scalar's, the platform it runs on, and, where those aren't released versions, as
// in a test binary, the build's own checksum.
func TestVersion(t *testing.T) {
	v := rulesAlone(t).Version()
	for _, want := range []string{"sieve ", "grammar ", "scalar ", "build sha256:", "platform " + runtime.GOOS + "/" + runtime.GOARCH} {
		if !strings.Contains(v, want) {
			t.Errorf("version %q has no %q", v, want)
		}
	}
}

func TestNewLearned(t *testing.T) {
	s, err := sieve.New(sieve.Options{Logger: quiet, Learned: []byte("what you'll do\trole\n")})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.Version(), "learned sha256:") {
		t.Errorf("version %q doesn't name the learned headings", s.Version())
	}
	_, err = sieve.New(sieve.Options{Logger: quiet, Learned: []byte("not a heading\n")})
	if d, ok := errors.AsType[*sieve.Diagnostic](err); !ok || d.Code != sieve.ArtefactMissing || strings.Count(d.Message, "learned headings") != 1 {
		t.Errorf("learned headings that aren't: %v, want %v, naming them once", err, sieve.ArtefactMissing)
	}
}

// An artefact named twice comes back once.
func TestParseWantTwice(t *testing.T) {
	r := sieve.Request{Ads: []sieve.Ad{ad("1")}, Want: []sieve.Artefact{sieve.Chunks, sieve.Facts}}
	once, err := rulesAlone(t).Parse(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	r.Want = append(r.Want, sieve.Facts, sieve.Chunks)
	twice, err := rulesAlone(t).Parse(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	if a, b := once.Ads[0], twice.Ads[0]; len(a.Chunks) != len(b.Chunks) || len(a.Facts) != len(b.Facts) {
		t.Errorf("asked twice, %d chunks and %d facts; once, %d and %d", len(b.Chunks), len(b.Facts), len(a.Chunks), len(a.Facts))
	}
}

// A deadline reached, or a caller gone, while the batch is placed leaves
// every ad in it not reached, to be sent again.
func TestParseDeadlineMidBatch(t *testing.T) {
	for _, c := range stops {
		ctx, cancel := c.ctx()
		s, err := sieve.New(sieve.Options{Classifier: cancelling{cancel}})
		if err != nil {
			t.Fatal(err)
		}
		bad := ad("2")
		bad.HTML = "<p>Intro line about the job here today.</p><p><strong>Zzyzx Corner</strong></p><p>We value zzyzx in all that the team does every day.</p>"
		res, err := s.Parse(ctx, sieve.Request{Ads: []sieve.Ad{ad("1"), bad}, Want: sieve.Artefacts})
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range res.Ads {
			if a.Status != sieve.NotReached || a.Code != c.code.String() {
				t.Errorf("%s: ad %s: %s %s, want not reached, %v", c.name, a.ID, a.Status, a.Code, c.code)
			}
		}
		cancel()
	}
}

// cancelling is a classifier whose deadline comes as it's asked.
type cancelling struct{ cancel func() }

func (c cancelling) Rank(ctx context.Context, _, _ []string) ([][]string, error) {
	c.cancel()
	return nil, ctx.Err()
}

func (cancelling) ID() string { return "cancelling" }

// An ad with no text, neither a title nor a word in its description,
// has nothing to place: it fails alone, as the caller's error.
func TestParseNoText(t *testing.T) {
	res, err := rulesAlone(t).Parse(context.Background(), sieve.Request{
		Ads:  []sieve.Ad{{ID: "e"}, {ID: "h", HTML: "<p> </p><br>"}, ad("1"), {ID: "t", Title: "Chef"}},
		Want: sieve.Artefacts,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range res.Ads {
		empty := a.ID == "e" || a.ID == "h"
		switch {
		case empty && (a.Status != sieve.Failed || a.Code != sieve.Unparseable.String()):
			t.Errorf("ad %s with no text: %s %s, want failed, %v", a.ID, a.Status, a.Code, sieve.Unparseable)
		case !empty && a.Status != sieve.OK:
			t.Errorf("ad %s: %s %s, want OK", a.ID, a.Status, a.Code)
		}
	}
}

// An ad's totals come in an object of their own, there only with the
// chunks, each field written even when zero, so that absent means not
// asked for and zero means zero (2026-0114's D3).
func TestParseTotals(t *testing.T) {
	s := rulesAlone(t)
	for _, c := range []struct {
		want   []sieve.Artefact
		totals bool
	}{
		{[]sieve.Artefact{sieve.Chunks}, true},
		{[]sieve.Artefact{sieve.Text, sieve.Facts}, false},
	} {
		res, err := s.Parse(context.Background(), sieve.Request{Ads: []sieve.Ad{ad("1")}, Want: c.want})
		if err != nil {
			t.Fatal(err)
		}
		a := res.Ads[0]
		if (a.Totals != nil) != c.totals {
			t.Errorf("want %v: totals %+v, want them there: %v", c.want, a.Totals, c.totals)
			continue
		}
		b, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		if !c.totals {
			if strings.Contains(string(b), "tokens") {
				t.Errorf("want %v: %s, want no totals", c.want, b)
			}
			continue
		}
		if a.Totals.Tokens == 0 || a.Totals.Embedded == 0 {
			t.Errorf("totals %+v, want tokens and embedded tokens", *a.Totals)
		}
		var zero struct{ Totals map[string]int }
		if err := json.Unmarshal(must(json.Marshal(sieve.AdResult{Totals: &sieve.Totals{}})), &zero); err != nil {
			t.Fatal(err)
		}
		if len(zero.Totals) != 3 {
			t.Errorf("zero totals %v, want all three written", zero.Totals)
		}
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// A chunk's use is one of the three, and none has a space, as the
// lab's "leave out" has (2026-0114's D4).
func TestParseUse(t *testing.T) {
	res, err := rulesAlone(t).Parse(context.Background(), sieve.Request{Ads: []sieve.Ad{ad("1")}, Want: []sieve.Artefact{sieve.Chunks}})
	if err != nil {
		t.Fatal(err)
	}
	left := false
	for _, c := range res.Ads[0].Chunks {
		switch c.Use {
		case sieve.Embed, sieve.Metadata:
		case sieve.LeaveOut:
			left = true
		default:
			t.Errorf("chunk %q: use %q, want one of the three", c.Kind, c.Use)
		}
	}
	if !left || sieve.LeaveOut != "leave_out" {
		t.Errorf("left out: %v, as %q; want a chunk left out, as leave_out", left, sieve.LeaveOut)
	}
}

// The places the sieve knows are an option, in the version stamp: a
// line naming only places atop an ad is its location, placed in the
// details, when the sieve knows them, and the opening when it doesn't;
// the lab's process-wide places never reach the library.
func TestParsePlaces(t *testing.T) {
	a := sieve.Ad{ID: "1", Title: "Legionella Plumber", HTML: `<p>Plumber Legionella Remedial</p><p>Leeds / Bradford</p>` +
		`<p>We're looking for an experienced plumber to join our busy team.</p>`}
	chunk.UsePlaces([]string{"Leeds", "Bradford"}) // as chunkd sets them
	defer chunk.UsePlaces(nil)
	for _, c := range []struct {
		places  []byte
		details bool
	}{
		{nil, false},
		{[]byte("Leeds\nBradford\n"), true},
	} {
		s, err := sieve.New(sieve.Options{Places: c.places, Logger: quiet})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(s.Version(), "places sha256:") != (c.places != nil) {
			t.Errorf("places %q: version %q", c.places, s.Version())
		}
		res, err := s.Parse(context.Background(), sieve.Request{Ads: []sieve.Ad{a}, Want: []sieve.Artefact{sieve.Chunks}})
		if err != nil {
			t.Fatal(err)
		}
		details := false
		for _, ch := range res.Ads[0].Chunks {
			details = details || ch.Kind == "details" && slices.Contains(ch.Fields, sieve.Field{Label: "location", Value: "Leeds / Bradford"})
		}
		if details != c.details {
			t.Errorf("places %q: %+v; want the places in the details: %v", c.places, res.Ads[0].Chunks, c.details)
		}
	}
}
