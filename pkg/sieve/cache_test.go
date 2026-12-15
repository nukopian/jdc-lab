package sieve_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"hash/fnv"
	"log/slog"
	"strings"
	"sync"
	"testing"

	isieve "github.com/nukopian/jdc-lab/internal/sieve"
	"github.com/nukopian/jdc-lab/pkg/sieve"
)

func TestMemoryCache(t *testing.T) {
	ctx := context.Background()
	c := sieve.NewMemoryCache(3*(128+2) + 10) // room for three entries of a one-byte key and value, and a little
	for _, k := range []string{"a", "b", "c"} {
		if err := c.Set(ctx, k, []byte(k)); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok, _ := c.Get(ctx, "a"); !ok { // a is now the most recently used
		t.Fatal("a: missing")
	}
	c.Set(ctx, "d", []byte("d")) // b, the least recently used, goes
	for k, want := range map[string]bool{"a": true, "b": false, "c": true, "d": true} {
		if v, ok, err := c.Get(ctx, k); ok != want || err != nil || (ok && string(v) != k) {
			t.Errorf("%s: %q, %v, %v; want held %v", k, v, ok, err, want)
		}
	}
	if c.Len() != 3 || c.Size() != 3*130 {
		t.Errorf("%d entries, %d bytes; want 3, %d", c.Len(), c.Size(), 3*130)
	}
	c.Set(ctx, "a", []byte("aa")) // replaced, not added
	if c.Len() != 3 || c.Size() != 3*130+1 {
		t.Errorf("after replacing: %d entries, %d bytes; want 3, %d", c.Len(), c.Size(), 3*130+1)
	}
	c.Set(ctx, "big", make([]byte, 1000)) // bigger than the cache: not kept, nothing dropped
	if _, ok, _ := c.Get(ctx, "big"); ok || c.Len() != 3 {
		t.Errorf("a value bigger than the cache: kept %v, %d entries", ok, c.Len())
	}
}

// varied is a classifier whose verdict differs from line to line, so a
// verdict given back for the wrong line would show, and that counts the
// lines it's asked about.
type varied struct {
	mu    sync.Mutex
	lines int
}

func (c *varied) Rank(_ context.Context, headings, texts []string) ([][]string, error) {
	c.mu.Lock()
	c.lines += len(texts)
	c.mu.Unlock()
	out := make([][]string, len(texts))
	for i := range texts {
		h := fnv.New32a()
		h.Write([]byte(headings[i] + "\x00" + texts[i]))
		n := int(h.Sum32()) % len(isieve.SixKinds)
		out[i] = append(append([]string{}, isieve.SixKinds[n:]...), isieve.SixKinds[:n]...)
	}
	return out, nil
}

func (*varied) ID() string { return "varied" }

func (c *varied) asked() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lines
}

// sample is a handful of ads that share some lines and not others, one
// sent twice under two ids, and one with no text.
func sample() []sieve.Ad {
	other := ad("3")
	other.HTML = strings.Replace(html, "Loading vehicles", "Checking stock", 1)
	other.Title = "Picker"
	return []sieve.Ad{ad("1"), ad("2"), other, badAd(), {ID: "5", Title: "Empty", HTML: "<p></p>"}}
}

func parseJSON(t *testing.T, s *sieve.Sieve, r sieve.Request) []byte {
	t.Helper()
	res, err := s.Parse(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A cache changes no answer: each request is answered the same with it
// as without, cold and warm, whatever the artefacts asked for, and the
// warm cache asks the classifier nothing.
func TestCacheChangesNothing(t *testing.T) {
	plain := &varied{}
	without := must(sieve.New(sieve.Options{Classifier: plain, Logger: quiet}))
	cached := &varied{}
	with := must(sieve.New(sieve.Options{Classifier: cached, Cache: sieve.NewMemoryCache(1 << 20), Logger: quiet}))
	for _, want := range [][]sieve.Artefact{{sieve.Facts}, sieve.Artefacts, {sieve.Text}, {sieve.Chunks}} {
		r := sieve.Request{Ads: sample(), Want: want}
		before := cached.asked()
		got := parseJSON(t, with, r)
		if w := parseJSON(t, without, r); !bytes.Equal(got, w) {
			t.Errorf("want %v: with the cache\n%s\nwithout\n%s", want, got, w)
		}
		if before > 0 && cached.asked() != before {
			t.Errorf("want %v: the classifier asked about %d lines with a warm cache", want, cached.asked()-before)
		}
	}
	if cached.asked() == 0 || cached.asked() >= plain.asked() {
		t.Errorf("the classifier asked about %d lines with the cache, %d without", cached.asked(), plain.asked())
	}
}

// Ads that are new share the verdicts of lines seen before: only the
// new lines go to the classifier.
// unplaced is an ad whose lines, under a heading the rules don't know,
// go to the classifier.
const unplaced = "<p>Intro line about the job here today.</p><p><strong>Zzyzx Corner</strong></p>" +
	"<p>We value zzyzx in all that the team does every day.</p>" +
	"<p>Our people grow with us across the whole of the region.</p>" +
	"<p>Every site has its own garden for the team to enjoy.</p>"

func TestCacheVerdicts(t *testing.T) {
	c := &varied{}
	s := must(sieve.New(sieve.Options{Classifier: c, Cache: sieve.NewMemoryCache(1 << 20), Logger: quiet}))
	lines := unplaced
	parseJSON(t, s, sieve.Request{Ads: []sieve.Ad{{ID: "1", Title: "Picker", HTML: lines}}, Want: sieve.Artefacts})
	first := c.asked()
	// A new ad, so not answered whole from the cache, with one new line.
	again := sieve.Ad{ID: "2", Title: "Picker", HTML: lines + "<p>One more line, never seen before, about the job.</p>"}
	parseJSON(t, s, sieve.Request{Ads: []sieve.Ad{again}, Want: sieve.Artefacts})
	if n := c.asked() - first; first < 2 || n != 1 {
		t.Errorf("the classifier asked about %d lines of the first ad, and %d of the second; want 2 or more, then only the new one", first, n)
	}
}

// failing is a store that always fails.
type failing struct{}

func (failing) Get(context.Context, string) ([]byte, bool, error) {
	return nil, false, errors.New("store gone")
}
func (failing) Set(context.Context, string, []byte) error { return errors.New("store gone") }

// A store that fails costs only the work: every ad is answered as
// without a cache, and the failure is logged, once, with its code.
func TestCacheFails(t *testing.T) {
	var log bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&log, nil))
	with := must(sieve.New(sieve.Options{Classifier: &varied{}, Cache: failing{}, Logger: logger}))
	without := must(sieve.New(sieve.Options{Classifier: &varied{}, Logger: quiet}))
	r := sieve.Request{Ads: sample(), Want: sieve.Artefacts}
	if got, want := parseJSON(t, with, r), parseJSON(t, without, r); !bytes.Equal(got, want) {
		t.Errorf("with a failing store\n%s\nwithout a cache\n%s", got, want)
	}
	if n := strings.Count(log.String(), sieve.CacheFailed.String()); n != 1 {
		t.Errorf("%v logged %d times, want once: %s", sieve.CacheFailed, n, log.String())
	}
}

func TestVectorKey(t *testing.T) {
	k := sieve.VectorKey("model", 384, "text")
	for _, other := range []string{sieve.VectorKey("model", 768, "text"), sieve.VectorKey("other", 384, "text"),
		sieve.VectorKey("model", 384, "other"), sieve.VectorKey("model", 3, "84text")} {
		if other == k {
			t.Errorf("two vectors share the key %s", k)
		}
	}
	if k != sieve.VectorKey("model", 384, "text") || !strings.HasPrefix(k, "sieve/vector/v1/") {
		t.Errorf("%s: want the same key each time, prefixed", k)
	}
}

// miscounting ranks one line too few, or too many, as a faulty
// classifier might.
type miscounting struct {
	varied
	by int
}

func (c *miscounting) Rank(ctx context.Context, headings, texts []string) ([][]string, error) {
	out, _ := c.varied.Rank(ctx, headings, texts)
	if c.by < 0 {
		return out[:len(out)-1], nil
	}
	return append(out, isieve.SixKinds), nil
}

// A classifier that ranks the wrong number of lines fails a request
// the same with a cache as without, and leaves nothing in the cache: a
// short answer can't be matched to its lines.
func TestCacheMiscounted(t *testing.T) {
	for _, by := range []int{-1, 1} {
		plain := must(sieve.New(sieve.Options{Classifier: &miscounting{by: by}, Logger: quiet}))
		mc := sieve.NewMemoryCache(1 << 20)
		cached := must(sieve.New(sieve.Options{Classifier: &miscounting{by: by}, Cache: mc, Logger: quiet}))
		r := sieve.Request{Ads: []sieve.Ad{{ID: "1", Title: "Picker", HTML: unplaced}}, Want: sieve.Artefacts}
		a, b := parseJSON(t, plain, r), parseJSON(t, cached, r)
		if !strings.Contains(string(a), `"status":"failed"`) {
			t.Fatalf("by %d: without a cache %s; want the ad failed", by, a)
		}
		if string(a) != string(b) {
			t.Errorf("by %d: with a cache\n%s\nwant as without\n%s", by, b, a)
		}
		if mc.Len() != 0 {
			t.Errorf("by %d: the cache holds %d entries; want none", by, mc.Len())
		}
	}
}
