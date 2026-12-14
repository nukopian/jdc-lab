package sieve_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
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
		if got[i].Kind != string(c.Kind) || got[i].Text != c.Text || string(got[i].Use) != c.Use {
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

func TestParseDeadline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, err := rulesAlone(t).Parse(ctx, sieve.Request{Ads: []sieve.Ad{ad("1"), ad("2")}, Want: sieve.Artefacts})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range res.Ads {
		if a.Status != sieve.NotReached || a.Code != sieve.DeadlineReached.String() {
			t.Errorf("ad %s: %s %s, want not reached, %v", a.ID, a.Status, a.Code, sieve.DeadlineReached)
		}
	}
}

// classifier is a classifier that calls each line the role, unless it
// fails or panics on the ad whose text holds bad.
type classifier struct {
	bad   string
	panic bool
}

func (c classifier) Rank(_ context.Context, _, texts []string) ([][]string, error) {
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

// One bad ad fails alone; the others in its batch are placed.
func TestParseOneBad(t *testing.T) {
	bad := ad("bad")
	bad.HTML = "<p>Intro line about the job here today.</p><p><strong>Zzyzx Corner</strong></p><p>We value zzyzx in all that the team does every day.</p>"
	for _, c := range []classifier{{bad: "zzyzx"}, {bad: "zzyzx", panic: true}} {
		s, err := sieve.New(sieve.Options{Classifier: c})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(s.Version(), "classifier test") {
			t.Errorf("version %q doesn't name the classifier", s.Version())
		}
		res, err := s.Parse(context.Background(), sieve.Request{Ads: []sieve.Ad{ad("1"), bad, ad("2")}, Want: sieve.Artefacts})
		if err != nil {
			t.Fatal(err)
		}
		want := sieve.Unparseable
		if c.panic {
			want = sieve.PanicRecovered
		}
		for _, a := range res.Ads {
			switch {
			case a.ID == "bad" && (a.Status != sieve.Failed || a.Code != want.String()):
				t.Errorf("panic %t: the bad ad %s %s, want failed, %v", c.panic, a.Status, a.Code, want)
			case a.ID != "bad" && a.Status != sieve.OK:
				t.Errorf("panic %t: ad %s %s %s, want OK", c.panic, a.ID, a.Status, a.Message)
			}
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
	if _, err := sieve.New(sieve.Options{Logger: quiet, Learned: []byte("not a heading\n")}); err == nil {
		t.Error("learned headings that aren't: no error")
	}
}
