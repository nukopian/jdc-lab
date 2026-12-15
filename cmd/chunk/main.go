// Command chunk prints the chunks of job ads, as an embedding job would
// ask for them (see internal/chunk): each section with its kind, what to
// do with it (embed it, keep it as metadata, or leave it out), about how
// many tokens it is, and what placed it in its section; boilerplate and
// unmapped text are gathered in a chunk of their own.
//
//	chunk [-json | -yaml] [-sentences] [-classify=false] [-learned=false] [-run DIR] [-title TITLE] AD...
//	chunk -pages FILE [-run DIR] [-classify=false] [-learned=false]
//	chunk -places [-run DIR]
//
// An AD is an ad's ID in the run's ads, or a file of an ad's HTML, or "-"
// for HTML on standard input; -title gives a file's title, which the
// sieve uses to find the ad repeating it. It prints each ad's chunks as
// text to read; with -json as one JSON object
// a line, for programs; or with -yaml as a YAML document each, for
// people, each chunk's text a block of its lines.
//
// Roadmap 2026-0079's sieve places the lines (see internal/sieve), and
// roadmap 2026-0040's classifier, run from Go, what the sieve leaves (see
// internal/classifier), which needs ONNX Runtime and the exported model
// (docs/SETUP.md). -classify=false runs the sieve without it; -sentences
// places a paragraph of sentences sentence by sentence (D14). The sieve
// places the lines under the headings
// it learned from the classifier's labels, reviewed, before the
// classifier (roadmap 2026-0081); -learned=false leaves them to it.
//
// With -places, it prints the places the run's ads are in, a line each,
// as the sieve knows them, and as sieved's -places takes them.
//
// With -pages, it writes the ads FILE lists as web pages, each ad as
// posted beside its chunks (see internal/page), into FILE's folder: a
// page for each, ID.html, and index.html, listing them. Each line of
// FILE is an ad's ID, a tab, and why it's there; a line starting "#" is
// a comment. Each page shows the ad's chunks as the sieve places them,
// with the classifier unless -classify=false.
//
// From the lab's folder:
//
//	go run ./cmd/chunk 225682916
//	go run ./cmd/chunk -yaml 225682916
//	go run ./cmd/chunk -json -title "Driver" ad.html
//	go run ./cmd/chunk -pages data/pages/ads.tsv
//
// or, once installed with `go install ./cmd/...`, just chunk.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/page"
	"github.com/nukopian/jdc-lab/internal/placing"
	"github.com/nukopian/jdc-lab/internal/sieve"
)

func main() {
	log.SetFlags(0)
	asJSON := flag.Bool("json", false, "write each ad as a line of JSON")
	asYAML := flag.Bool("yaml", false, "write each ad as a YAML document")
	run := flag.String("run", "data/runs/latest", "the run whose ads to use")
	title := flag.String("title", "", "the title of an ad given as HTML")
	pages := flag.String("pages", "", "write the ads this file lists as pages, beside it")
	bySentence := flag.Bool("sentences", false, "a paragraph of sentences placed sentence by sentence (D14)")
	classify := flag.Bool("classify", true, "have the classifier place what the sieve leaves (roadmap 2026-0040)")
	learned := flag.Bool("learned", true, "the sieve places lines under the headings it learned from the classifier first (roadmap 2026-0081)")
	listPlaces := flag.Bool("places", false, "print the places the run's ads are in, a line each, for sieved's -places")
	flag.Parse()
	if *listPlaces {
		places, err := chunk.PlacesOf(filepath.Join(*run, "ads.jsonl"))
		if err != nil {
			log.Fatal(err)
		}
		w := bufio.NewWriter(os.Stdout)
		for _, p := range places {
			fmt.Fprintln(w, p)
		}
		if err := w.Flush(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *pages == "" && flag.NArg() == 0 {
		log.Fatal("usage: chunk [-json | -yaml] [-sentences] [-classify=false] [-learned=false] [-run DIR] [-title TITLE] AD...\n       chunk -pages FILE [-run DIR] [-classify=false] [-learned=false]\n       chunk -places [-run DIR]")
	}
	if *pages != "" && (flag.NArg() > 0 || *asJSON || *asYAML || *title != "" || *bySentence) {
		log.Fatal("chunk: -pages takes the ads from its file, with -run, -classify and -learned only")
	}
	if *asJSON && *asYAML {
		log.Fatal("chunk: -json or -yaml, not both")
	}
	places, err := chunk.PlacesOf(filepath.Join(*run, "ads.jsonl"))
	if err != nil {
		log.Fatal(err)
	}
	chunk.UsePlaces(places)
	o, done, err := placing.Sieve("chunk", *classify, *learned)
	if err != nil {
		log.Fatalf("chunk: %v", err)
	}
	defer done()
	o.Sentences = *bySentence
	sieved := func(a ads.Ad) chunk.Ad {
		c, err := o.OfAd(a)
		if err != nil {
			log.Fatal(err)
		}
		return c
	}
	if *pages != "" {
		if err := writePages(*pages, *run, sieved); err != nil {
			log.Fatal(err)
		}
		return
	}

	as, err := find(flag.Args(), *run, *title)
	if err != nil {
		log.Fatal(err)
	}
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	// The sieve places the ads a block at a time, so that the classifier
	// is asked of many ads' lines at once, which it batches well.
	at := func(i int) (string, sieve.Sectioned) {
		return as[i].ID, sieve.Sectioned{Title: as[i].Title, Sections: chunk.SectionsOf(as[i])}
	}
	for c, err := range o.Blocks(len(as), at) {
		if err != nil {
			log.Fatal(err)
		}
		if *asYAML {
			fmt.Fprintln(w, "---")
			if err := c.WriteYAML(w); err != nil {
				log.Fatal(err)
			}
			continue
		}
		if *asJSON {
			enc := json.NewEncoder(w)
			enc.SetEscapeHTML(false)
			if err := enc.Encode(c); err != nil {
				log.Fatal(err)
			}
			continue
		}
		if err := c.WriteText(w); err != nil {
			log.Fatal(err)
		}
	}
}

// find returns the ads args name, in order: each a file of HTML, "-" for
// standard input, or an ID in the run's ads. The IDs are found in one
// reading of the run's ads, however many there are.
func find(args []string, run, title string) ([]ads.Ad, error) {
	as := make([]ads.Ad, len(args))
	var ids []string
	var at []int // where in args each of ids is
	for i, arg := range args {
		if arg == "-" {
			b, err := io.ReadAll(os.Stdin)
			if err != nil {
				return nil, err
			}
			as[i] = ads.Ad{ID: "-", Title: title, HTML: string(b)}
			continue
		}
		if b, err := os.ReadFile(arg); err == nil {
			as[i] = ads.Ad{ID: filepath.Base(arg), Title: title, HTML: string(b)}
			continue
		}
		ids, at = append(ids, arg), append(at, i)
	}
	if len(ids) == 0 {
		return as, nil
	}
	found, err := ads.FindAll(filepath.Join(run, "ads.jsonl"), ids)
	var nf *ads.NotFoundError
	if errors.As(err, &nf) {
		return nil, fmt.Errorf("chunk: %s: no such file, nor an ad of that ID in %s", strings.Join(nf.IDs, ", "), run)
	}
	if err != nil {
		return nil, err
	}
	for j, id := range ids {
		as[at[j]] = found[id]
	}
	return as, nil
}

// writePages writes the ads the file at list names as pages, beside it,
// with an index.
func writePages(list, run string, sieved func(ads.Ad) chunk.Ad) error {
	b, err := os.ReadFile(list)
	if err != nil {
		return err
	}
	why := map[string]string{}
	var ids []string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		id, reason, _ := strings.Cut(l, "\t")
		id = strings.TrimSpace(id)
		if _, dup := why[id]; dup {
			return fmt.Errorf("chunk: %s: %s is listed twice", list, id)
		}
		if id != filepath.Base(id) || strings.HasPrefix(id, ".") || strings.Contains(id, " ") {
			return fmt.Errorf("chunk: %s: %q isn't an ad's ID; is a tab missing after it?", list, id)
		}
		ids = append(ids, id)
		why[id] = strings.TrimSpace(reason)
	}
	found := map[string]ads.Ad{}
	for a, err := range ads.File(filepath.Join(run, "ads.jsonl")) {
		if err != nil {
			return err
		}
		if _, ok := why[a.ID]; ok {
			if _, seen := found[a.ID]; !seen {
				found[a.ID] = a
			}
		}
	}
	const title = "Job ads before and after chunking"
	dir := filepath.Dir(list)
	var es []page.Entry
	for _, id := range ids {
		a, ok := found[id]
		if !ok {
			return fmt.Errorf("chunk: %s: no ad of that ID in %s", id, run)
		}
		e := page.Entry{Ad: page.Ad{Ad: a, Chunks: sieved(a), Why: why[id]}, File: id + ".html"}
		if err := writeFile(filepath.Join(dir, e.File), func(w io.Writer) error { return page.Write(w, e.Ad, title) }); err != nil {
			return err
		}
		es = append(es, e)
	}
	if err := writeFile(filepath.Join(dir, "index.html"), func(w io.Writer) error { return page.WriteIndex(w, title, es) }); err != nil {
		return err
	}
	fmt.Printf("%d pages and their index written to %s\n", len(es), dir)
	return nil
}

// writeFile creates the file at path, and has write fill it.
func writeFile(path string, write func(io.Writer) error) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	w := bufio.NewWriter(f)
	if err := write(w); err != nil {
		return err
	}
	return w.Flush()
}
