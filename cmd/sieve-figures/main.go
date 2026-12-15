// Command sieve-figures takes the figures a deployment of the sieve is
// sized by (roadmap 2026-0116; see internal/figures), with the
// conditions they were taken in, so that a later run compares like for
// like: how long ads take, one at a time or in batches, the CPU an ad
// costs and the memory the process holds, and, with -repeats, how often
// the sieve's work repeats over a run's ads.
//
//	sieve-figures [-ads FILE] [-ids FILE] [-n N] [-batch N] [-want LIST]
//	              [-classifier DIR] [-learned FILE] [-places FILE] [-threads N]
//	              [-cache MiB] [-warm=false] [-url URL] [-repeats] [-json] [-cpuprofile FILE]
//
// It reads the ads of a run, the latest's by default, each id once, in
// the file's order, or those -ids lists, a line each, and takes the
// first -n, all by default. It times them through a sieve of its own,
// built as sieved's flags of the same names would build it, or, with
// -url, through a running sieved, whose CPU and memory are then its own
// to read. -batch sets how many ads go in each request, 1 by default:
// one ad at a time, as a caller waiting on one ad sees it. Before the
// timed pass, it sends them all once untimed, unless -warm=false.
//
// The figures are only as good as the machine is quiet: it says the
// load average as it started, and the commit, and whether the tree had
// changes. Take them with nothing else running.
//
// From the lab's folder:
//
//	go run ./cmd/sieve-figures -classifier models/classifier-minilm-l6-six -learned data/learned/headings.txt -places data/runs/latest/places.txt -n 500
//	go run ./cmd/sieve-figures -learned data/learned/headings.txt -places data/runs/latest/places.txt -batch 50
//	go run ./cmd/sieve-figures -url http://127.0.0.1:8080 -n 500
//	go run ./cmd/sieve-figures -repeats -classifier models/classifier-minilm-l6-six -learned data/learned/headings.txt -places data/runs/latest/places.txt
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"runtime/pprof"
	"strings"
	"time"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/figures"
	"github.com/nukopian/jdc-lab/pkg/sieve"
	"github.com/nukopian/jdc-lab/pkg/sieve/onnx"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("sieve-figures: ")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string, w io.Writer) error {
	fs := flag.NewFlagSet("sieve-figures", flag.ContinueOnError)
	adsFile := fs.String("ads", "data/runs/latest/ads.jsonl", "the run's ads")
	idsFile := fs.String("ids", "", "a file of the ads' ids to take, a line each; none, every ad")
	n := fs.Int("n", 0, "how many ads to take; 0, all")
	batch := fs.Int("batch", 1, "ads in each request")
	want := fs.String("want", "chunks,facts", "the artefacts to ask for, by commas")
	classifier := fs.String("classifier", "", "the classifier's folder; none, rules alone")
	learned := fs.String("learned", "", "the learned headings' file")
	places := fs.String("places", "", "the places' file")
	threads := fs.Int("threads", 0, "threads the classifier runs on; 0, one a core")
	cache := fs.Int("cache", 0, "MiB of cache; 0, none")
	warm := fs.Bool("warm", true, "send every ad once, untimed, first")
	url := fs.String("url", "", "a running sieved's base URL, to time it rather than a sieve of its own")
	repeats := fs.Bool("repeats", false, "count what repeats, rather than timing")
	asJSON := fs.Bool("json", false, "print the figures as one JSON object")
	cpuprofile := fs.String("cpuprofile", "", "write a CPU profile of the timed pass to this file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || *batch < 1 || *n < 0 || *cache < 0 {
		fs.Usage()
		return fmt.Errorf("bad arguments")
	}
	var arts []sieve.Artefact
	for a := range strings.SplitSeq(*want, ",") {
		arts = append(arts, sieve.Artefact(strings.TrimSpace(a)))
	}

	as, err := read(*adsFile, *idsFile, *n)
	if err != nil {
		return err
	}

	var p figures.Parser
	var counter *figures.Counter
	var counted *figures.CountingCache
	var s *sieve.Sieve
	version, through := "", ""
	if *url != "" {
		if *repeats {
			return fmt.Errorf("-repeats counts through a sieve of its own, not -url")
		}
		c := figures.Client{URL: *url}
		res, err := c.Parse(ctx, sieve.Request{Ads: as[:1], Want: arts})
		if err != nil {
			return err
		}
		p, version, through = c, res.Version, "sieved at "+*url
	} else {
		var o sieve.Options
		if *places != "" {
			if o.Places, err = os.ReadFile(*places); err != nil {
				return err
			}
		}
		if *learned != "" {
			if o.Learned, err = os.ReadFile(*learned); err != nil {
				return err
			}
		}
		if *classifier != "" {
			c, err := onnx.Load(*classifier, onnx.Threads(*threads))
			if err != nil {
				return err
			}
			defer c.Close()
			o.Classifier = c
			if *repeats {
				counter = &figures.Counter{Classifier: c}
				o.Classifier = counter
			}
		}
		if *cache > 0 {
			counted = &figures.CountingCache{Cache: sieve.NewMemoryCache(int64(*cache) << 20)}
			o.Cache = counted
		}
		if s, err = sieve.New(o); err != nil {
			return err
		}
		p, version = s, s.Version()
		through = fmt.Sprintf("the library, threads %d, cache %d MiB", *threads, *cache)
	}

	conds := figures.Conds(version, through)
	out := struct {
		Conditions figures.Conditions `json:"conditions"`
		Timing     *figures.Timing    `json:"timing,omitempty"`
		Repeats    *figures.Repeats   `json:"repeats,omitempty"`
		Cache      *figures.Hits      `json:"cache,omitempty"`
	}{Conditions: conds}
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			return err
		}
		defer pprof.StopCPUProfile()
	}
	if *repeats {
		r, err := figures.Count(ctx, s, counter, as, max(*batch, 50))
		if err != nil {
			return err
		}
		out.Repeats = &r
	} else {
		t, err := figures.Time(ctx, p, as, *batch, arts, *warm)
		if err != nil {
			return err
		}
		out.Timing = &t
	}

	if counted != nil {
		h := counted.Hits()
		out.Cache = &h
	}
	if *asJSON {
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(out)
	}
	fmt.Fprintf(w, "%s, commit %s\n%s, %d CPUs, %s, %s, load %.2f as it started\n%s\nthrough %s\n",
		conds.Date, conds.Commit, conds.Machine, conds.CPUs, conds.OS, conds.Go, conds.Load, conds.Version, conds.Through)
	if r := out.Repeats; r != nil {
		fmt.Fprintf(w, "ads %d, distinct %d (%s repeat)\n", r.Ads, r.DistinctAds, share(r.Ads-r.DistinctAds, r.Ads))
		fmt.Fprintf(w, "texts they sieve to: distinct %d (%s repeat)\n", r.DistinctTexts, share(r.Ads-r.DistinctTexts, r.Ads))
		if counter != nil {
			fmt.Fprintf(w, "lines asked of the classifier %d, distinct %d (%s repeat)\n", r.Lines, r.DistinctLines, share(r.Lines-r.DistinctLines, r.Lines))
		}
	}
	if t := out.Timing; t != nil {
		sp := t.Spread
		fmt.Fprintf(w, "%d ads, %d a request, want %s: %.1f ads a second, %.2f ms of wall time an ad\n",
			t.Ads, t.Batch, *want, t.PerSecond, ms(t.WallPerAd))
		fmt.Fprintf(w, "a request: median %.1f ms, p90 %.1f, p95 %.1f, p99 %.1f, max %.1f\n", sp.Median, sp.P90, sp.P95, sp.P99, sp.Max)
		if *url == "" {
			fmt.Fprintf(w, "CPU an ad %.2f ms; peak memory %d MiB before the timed pass, %d MiB after\n",
				ms(t.CPUPerAd), t.Resting>>20, t.Peak>>20)
		}
		if h := out.Cache; h != nil {
			fmt.Fprintf(w, "cache, over every pass: verdicts %d hits of %d, ads %d of %d\n", h.Verdicts, h.VerdictLookups, h.Ads, h.AdLookups)
		}
		if t.Failed > 0 {
			fmt.Fprintf(w, "%d ads not ok\n", t.Failed)
		}
	}
	return nil
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func share(part, whole int) string {
	if whole == 0 {
		return "0%"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(part)/float64(whole))
}

// read gives the ads of the file, each id once, those of ids if it
// names a file, the first n if n isn't 0.
func read(file, ids string, n int) ([]sieve.Ad, error) {
	var only map[string]bool
	var order []string
	if ids != "" {
		f, err := os.Open(ids)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		only = map[string]bool{}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if id := strings.TrimSpace(sc.Text()); id != "" && !only[id] {
				only[id] = true
				order = append(order, id)
			}
		}
		if err := sc.Err(); err != nil {
			return nil, err
		}
	}
	byID := map[string]sieve.Ad{}
	var all []sieve.Ad
	for a, err := range ads.File(file) {
		if err != nil {
			return nil, err
		}
		if _, seen := byID[a.ID]; seen || (only != nil && !only[a.ID]) {
			continue
		}
		sa := sieve.Ad{ID: a.ID, Title: a.Title, HTML: a.HTML, Locations: a.Locations()}
		byID[a.ID] = sa
		all = append(all, sa)
		if only == nil && n > 0 && len(all) == n {
			break // no more needed, nor held
		}
	}
	if only != nil { // in the order ids lists them
		all = all[:0]
		for _, id := range order {
			if a, ok := byID[id]; ok {
				all = append(all, a)
			}
		}
	}
	if n > 0 && n < len(all) {
		all = all[:n]
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("%s: no ads", file)
	}
	return all, nil
}
