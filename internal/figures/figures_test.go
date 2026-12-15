package figures_test

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/figures"
	"github.com/nukopian/jdc-lab/pkg/sieve"
	"github.com/nukopian/jdc-lab/pkg/sieve/server"
)

func TestSpreadOf(t *testing.T) {
	ms := make([]float64, 100)
	for i := range ms {
		ms[i] = float64(100 - i) // 100 down to 1, out of order
	}
	got := figures.SpreadOf(ms)
	want := figures.Spread{N: 100, Median: 50, P90: 90, P95: 95, P99: 99, Max: 100}
	if got != want {
		t.Errorf("%+v, want %+v", got, want)
	}
	if one := figures.SpreadOf([]float64{7}); one.Median != 7 || one.P99 != 7 || one.Max != 7 {
		t.Errorf("one: %+v", one)
	}
	if none := figures.SpreadOf(nil); none != (figures.Spread{}) {
		t.Errorf("none: %+v", none)
	}
}

const html = `<p>We are looking for a Picker to join our busy team in Leeds.</p>
<p><strong>Requirements</strong></p><ul><li>A forklift licence</li></ul>
<p><strong>Zzyzx Corner</strong></p><p>We value zzyzx in all that the team does every day.</p>`

func adsOf(n int) []sieve.Ad {
	as := make([]sieve.Ad, n)
	for i := range as {
		as[i] = sieve.Ad{ID: string(rune('a' + i)), Title: "Picker", HTML: html}
	}
	as[n-1].HTML += "<p>Something else entirely, here today.</p>"
	return as
}

func newSieve(t *testing.T, o sieve.Options) *sieve.Sieve {
	t.Helper()
	o.Logger = slog.New(slog.DiscardHandler)
	s, err := sieve.New(o)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// The same ads time alike through the library and through sieved, and
// a cache in front counts a hit for each ad sent again.
func TestTime(t *testing.T) {
	ctx := context.Background()
	cc := &figures.CountingCache{Cache: sieve.NewMemoryCache(1 << 20)}
	s := newSieve(t, sieve.Options{Cache: cc})
	srv := httptest.NewServer(func() *server.Server {
		h := server.New(s, server.Options{Logger: slog.New(slog.DiscardHandler)})
		h.SetReady(true, "")
		return h
	}())
	defer srv.Close()
	for _, p := range []figures.Parser{s, figures.Client{URL: srv.URL}} {
		tm, err := figures.Time(ctx, p, adsOf(5), 2, []sieve.Artefact{sieve.Chunks}, true)
		if err != nil {
			t.Fatal(err)
		}
		if tm.Ads != 5 || tm.Batch != 2 || tm.Spread.N != 3 || tm.Failed != 0 || tm.PerSecond <= 0 || tm.WallPerAd != tm.Wall/5 {
			t.Errorf("%T: %+v; want 5 ads in 3 requests, none failed", p, tm)
		}
	}
	// 4 passes of 5 ads, 2 a request; ads b to d are a's twin, so only
	// a, b (looked up in the same request as a) and e miss, the first
	// time.
	if h := cc.Hits(); h.AdLookups != 20 || h.Ads != 17 {
		t.Errorf("%+v; want 17 hits of 20", h)
	}
}

func TestClientFails(t *testing.T) {
	s := newSieve(t, sieve.Options{})
	srv := httptest.NewServer(server.New(s, server.Options{Logger: slog.New(slog.DiscardHandler)})) // never ready
	defer srv.Close()
	_, err := figures.Client{URL: srv.URL}.Parse(context.Background(), sieve.Request{Ads: adsOf(1), Want: sieve.Artefacts})
	if err == nil || !strings.Contains(err.Error(), sieve.NotReady.String()) {
		t.Errorf("%v, want %v", err, sieve.NotReady)
	}
}

type fixed struct{}

func (fixed) Rank(_ context.Context, _, texts []string) ([][]string, error) {
	out := make([][]string, len(texts))
	for i := range out {
		out[i] = []string{"role", "summary", "requirements", "benefits", "boilerplate", "details"}
	}
	return out, nil
}
func (fixed) ID() string { return "fixed" }

func TestCount(t *testing.T) {
	c := &figures.Counter{Classifier: fixed{}}
	s := newSieve(t, sieve.Options{Classifier: c})
	as := adsOf(4)
	r, err := figures.Count(context.Background(), s, c, as, 3)
	if err != nil {
		t.Fatal(err)
	}
	if r.Ads != 4 || r.DistinctAds != 2 || r.DistinctTexts != 2 || r.Lines < 4 || r.DistinctLines >= r.Lines {
		t.Errorf("%+v; want 4 ads, 2 distinct, 2 texts, lines repeating", r)
	}
}

func TestConds(t *testing.T) {
	c := figures.Conds("v", "the test")
	if c.Version != "v" || c.Through != "the test" || c.CPUs < 1 || c.Go == "" || c.Date == "" {
		t.Errorf("%+v", c)
	}
}
