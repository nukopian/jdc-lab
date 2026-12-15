// Package figures takes the figures a deployment of the sieve is sized
// by (roadmap 2026-0116): how long an ad takes alone and in batches,
// the CPU and memory it costs, and how often its work repeats, with the
// conditions they were taken in, so that a later run can be compared
// like for like. cmd/sieve-figures runs it.
package figures

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/nukopian/jdc-lab/pkg/sieve"
)

// A Parser answers a request as the sieve does: a sieve.Sieve in this
// process, or a Client of a running sieved.
type Parser interface {
	Parse(ctx context.Context, r sieve.Request) (sieve.Result, error)
}

// A Client asks a running sieved, at its base URL, as
// http://127.0.0.1:8080.
type Client struct {
	URL  string
	HTTP *http.Client // nil means http.DefaultClient
}

// Parse posts the request to sieved's /v1/parse.
func (c Client) Parse(ctx context.Context, r sieve.Request) (sieve.Result, error) {
	body, err := json.Marshal(r)
	if err != nil {
		return sieve.Result{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.URL, "/")+"/v1/parse", bytes.NewReader(body))
	if err != nil {
		return sieve.Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return sieve.Result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var e struct{ Code, Message string }
		_ = json.NewDecoder(resp.Body).Decode(&e)
		return sieve.Result{}, fmt.Errorf("sieved: %d %s %s", resp.StatusCode, e.Code, e.Message)
	}
	var res sieve.Result
	return res, json.NewDecoder(resp.Body).Decode(&res)
}

// Conditions are what a figure was taken under: without them, two
// figures can't be compared.
type Conditions struct {
	Date    string  `json:"date"`
	Commit  string  `json:"commit"` // the lab's, with "+changes" if the tree had any
	Version string  `json:"version"`
	Machine string  `json:"machine"`
	CPUs    int     `json:"cpus"`
	OS      string  `json:"os"`
	Go      string  `json:"go"`
	Load    float64 `json:"load"` // the one-minute load average as it started
	Through string  `json:"through"`
}

// Conds gives the conditions now, for figures taken through a parser
// described by through, of a sieve whose version stamp is version.
func Conds(version, through string) Conditions {
	c := Conditions{
		Date: time.Now().UTC().Format(time.RFC3339), Version: version, Through: through,
		CPUs: runtime.NumCPU(), OS: runtime.GOOS + "/" + runtime.GOARCH, Go: runtime.Version(),
		Commit: "unknown", Machine: "unknown",
	}
	if out, err := exec.Command("git", "rev-parse", "HEAD").Output(); err == nil {
		c.Commit = strings.TrimSpace(string(out))
		if st, err := exec.Command("git", "status", "--porcelain", "--untracked-files=no").Output(); err == nil && len(st) > 0 {
			c.Commit += "+changes"
		}
	}
	c.Machine, c.Load = machine()
	return c
}

// machine names the CPU and gives the one-minute load average, where
// the system says them.
func machine() (string, float64) {
	name, load := "unknown", 0.0
	switch runtime.GOOS {
	case "darwin":
		if out, err := exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output(); err == nil {
			name = strings.TrimSpace(string(out))
		}
		if out, err := exec.Command("sysctl", "-n", "vm.loadavg").Output(); err == nil {
			fmt.Sscanf(strings.Trim(strings.TrimSpace(string(out)), "{ }"), "%g", &load)
		}
	case "linux":
		if out, err := exec.Command("sh", "-c", "grep -m1 'model name' /proc/cpuinfo | cut -d: -f2").Output(); err == nil {
			name = strings.TrimSpace(string(out))
		}
		if out, err := exec.Command("cat", "/proc/loadavg").Output(); err == nil {
			fmt.Sscanf(string(out), "%g", &load)
		}
	}
	return name, load
}

// Usage is the process's CPU time so far, and its peak resident memory.
type Usage struct {
	CPU  time.Duration
	Peak int64 // bytes
}

// Used gives the process's usage now.
func Used() Usage {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return Usage{}
	}
	peak := int64(ru.Maxrss)
	if runtime.GOOS != "darwin" { // Linux gives kilobytes; macOS bytes
		peak *= 1024
	}
	return Usage{CPU: time.Duration(ru.Utime.Nano() + ru.Stime.Nano()), Peak: peak}
}

// Spread is how long ads took, as milliseconds.
type Spread struct {
	N      int     `json:"n"`
	Median float64 `json:"median_ms"`
	P90    float64 `json:"p90_ms"`
	P95    float64 `json:"p95_ms"`
	P99    float64 `json:"p99_ms"`
	Max    float64 `json:"max_ms"`
}

// SpreadOf gives the spread of the times, in milliseconds. The
// percentiles are the nearest rank's.
func SpreadOf(ms []float64) Spread {
	if len(ms) == 0 {
		return Spread{}
	}
	s := slices.Clone(ms)
	slices.Sort(s)
	at := func(p float64) float64 {
		i := int(p*float64(len(s))+0.999999) - 1 // nearest rank
		return s[max(0, min(i, len(s)-1))]
	}
	return Spread{N: len(s), Median: at(0.5), P90: at(0.9), P95: at(0.95), P99: at(0.99), Max: s[len(s)-1]}
}

// Timing is what a pass over the ads measured.
type Timing struct {
	Ads       int           `json:"ads"`
	Batch     int           `json:"batch"`
	Wall      time.Duration `json:"wall_ns"`
	PerSecond float64       `json:"ads_per_second"`
	WallPerAd time.Duration `json:"wall_per_ad_ns"` // the pass's wall time over its ads
	Spread    Spread        `json:"spread"`         // of each request, a batch or an ad
	// CPU an ad and the peak memory are this process's: for a sieve in
	// it, not for sieved, whose own they are.
	// Resting is the peak before the timed pass, with the sieve built,
	// the ads read and, if warm, every ad sent once; Peak, after it.
	CPUPerAd time.Duration `json:"cpu_per_ad_ns,omitempty"`
	Resting  int64         `json:"resting_bytes,omitempty"`
	Peak     int64         `json:"peak_bytes,omitempty"`
	Failed   int           `json:"failed"`
}

// Time sends the ads in batches of size, one batch at a time, and times
// each. Before it, if warm, it sends them all once untimed, so that the
// first requests don't pay for what any later one is spared: pages
// faulted in, the classifier's first runs, a cache filled.
func Time(ctx context.Context, p Parser, ads []sieve.Ad, size int, want []sieve.Artefact, warm bool) (Timing, error) {
	batches := slices.Collect(slices.Chunk(ads, size))
	if warm {
		for _, b := range batches {
			if _, err := p.Parse(ctx, sieve.Request{Ads: b, Want: want}); err != nil {
				return Timing{}, err
			}
		}
	}
	runtime.GC()
	before := Used()
	t := Timing{Ads: len(ads), Batch: size, Resting: before.Peak}
	ms := make([]float64, 0, len(batches))
	start := time.Now()
	for _, b := range batches {
		begin := time.Now()
		res, err := p.Parse(ctx, sieve.Request{Ads: b, Want: want})
		if err != nil {
			return Timing{}, err
		}
		ms = append(ms, float64(time.Since(begin).Microseconds())/1000)
		for _, a := range res.Ads {
			if a.Status != sieve.OK {
				t.Failed++
			}
		}
	}
	t.Wall = time.Since(start)
	after := Used()
	t.PerSecond = float64(len(ads)) / t.Wall.Seconds()
	t.WallPerAd = t.Wall / time.Duration(len(ads))
	t.Spread = SpreadOf(ms)
	t.CPUPerAd = (after.CPU - before.CPU) / time.Duration(max(1, len(ads)))
	t.Peak = after.Peak
	return t, nil
}

// Repeats is how often the sieve's work repeats over a run's ads: the
// ads as sent, the lines asked of the classifier, and the texts the
// ads sieve to.
type Repeats struct {
	Ads           int `json:"ads"`
	DistinctAds   int `json:"distinct_ads"`
	Lines         int `json:"lines"` // asked of the classifier, with their headings
	DistinctLines int `json:"distinct_lines"`
	DistinctTexts int `json:"distinct_texts"`
}

// A Counter is a classifier that counts the lines it is asked about,
// and passes them on.
type Counter struct {
	sieve.Classifier
	mu    sync.Mutex
	lines int
	seen  map[[32]byte]bool
}

// Rank counts the lines, then asks the classifier it wraps.
func (c *Counter) Rank(ctx context.Context, headings, texts []string) ([][]string, error) {
	c.mu.Lock()
	if c.seen == nil {
		c.seen = map[[32]byte]bool{}
	}
	for i := range texts {
		c.lines++
		c.seen[sha256.Sum256([]byte(headings[i]+"\x00"+texts[i]))] = true
	}
	c.mu.Unlock()
	return c.Classifier.Rank(ctx, headings, texts)
}

// Count sieves the ads in batches of size, through a sieve whose
// classifier is c, and counts what repeats.
func Count(ctx context.Context, s *sieve.Sieve, c *Counter, ads []sieve.Ad, size int) (Repeats, error) {
	inputs, texts := map[[32]byte]bool{}, map[[32]byte]bool{}
	for _, a := range ads {
		inputs[sha256.Sum256([]byte(strings.Join(append([]string{a.Title, a.HTML}, a.Locations...), "\x00")))] = true
	}
	for b := range slices.Chunk(ads, size) {
		res, err := s.Parse(ctx, sieve.Request{Ads: b, Want: []sieve.Artefact{sieve.Text}})
		if err != nil {
			return Repeats{}, err
		}
		for _, a := range res.Ads {
			texts[sha256.Sum256([]byte(a.Text))] = true
		}
	}
	r := Repeats{Ads: len(ads), DistinctAds: len(inputs), DistinctTexts: len(texts)}
	if c != nil {
		c.mu.Lock()
		r.Lines, r.DistinctLines = c.lines, len(c.seen)
		c.mu.Unlock()
	}
	return r, nil
}

// A CountingCache is a cache that counts its lookups and hits, by kind,
// and passes them on.
type CountingCache struct {
	sieve.Cache
	mu sync.Mutex
	h  Hits
}

// Hits are a cache's lookups and hits, by kind.
type Hits struct {
	VerdictLookups int `json:"verdict_lookups"`
	Verdicts       int `json:"verdict_hits"`
	AdLookups      int `json:"ad_lookups"`
	Ads            int `json:"ad_hits"`
}

// Get counts the lookup, by its key's kind, then asks the cache it wraps.
func (c *CountingCache) Get(ctx context.Context, key string) ([]byte, bool, error) {
	v, ok, err := c.Cache.Get(ctx, key)
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case strings.HasPrefix(key, "sieve/verdict/"):
		c.h.VerdictLookups++
		if ok {
			c.h.Verdicts++
		}
	case strings.HasPrefix(key, "sieve/ad/"):
		c.h.AdLookups++
		if ok {
			c.h.Ads++
		}
	}
	return v, ok, err
}

// Hits gives the counts so far.
func (c *CountingCache) Hits() Hits {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.h
}
