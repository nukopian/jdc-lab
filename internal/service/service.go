// Package service serves the chunker over HTTP (roadmap 2026-0060): a
// JSON API to find a run's ads and chunk one, or chunk an ad given as a
// title and description; and pages that use it, to find an ad, or paste
// one, and see it beside its chunks, as internal/page draws them.
//
// Boilerplate is judged as cmd/chunk judges it, by the run's
// boilerplate/repeated.tsv: the texts the boilerplate stage found
// repeated, by their own key. That misses near-copies, and standard text
// with the ad's own title or place written in, which the stage finds by
// reading every ad.
//
// The API:
//
//	GET  /api/ads?q=words   the ad of that ID, the ads whose title and place have every word, then those whose text has
//	GET  /api/ads/{id}      an ad and its chunks
//	POST /api/chunk         a {"title", "description", "location"} ad and its chunks
//
// and the pages, GET /, GET /ads/{id} and POST /paste.
package service

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	xhtml "golang.org/x/net/html"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/boilerplate"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/page"
	"github.com/nukopian/jdc-lab/internal/sieve"
)

// PastedID is the ID a pasted ad is given.
const PastedID = "pasted"

// MaxResults is how many ads a search lists at most.
const MaxResults = 50

// maxBody is the most a request's body may hold: a long ad is tens of
// kilobytes.
const maxBody = 1 << 20

// A Service holds a run's ads and its boilerplate, to find and chunk ads.
type Service struct {
	ads    []ads.Ad       // the first ad of each ID, in the run's order
	byID   map[string]int // where each ID's ad is in ads
	search []string       // each ad's title and place, in lower case, to search
	text   []string       // each ad's title, place and text, in lower case, to search next
	boiler map[string]bool
	sieve  *sieve.Options // how the sieve places an ad's lines, or nil for the chunker (see Sieve)
	pages  *sieve.Options // how the pages' sieve tab places them, with the chunker's API (see PagesSieve)
}

// New returns a Service for the ads as, keeping the first of each ID, and
// boiler, the keys of the texts found to be boilerplate (see
// boilerplate.Verdicts).
func New(as []ads.Ad, boiler map[string]bool) *Service {
	s := &Service{byID: map[string]int{}, boiler: boiler}
	for _, a := range as {
		if _, seen := s.byID[a.ID]; seen {
			continue
		}
		s.byID[a.ID] = len(s.ads)
		s.ads = append(s.ads, a)
		head := strings.ToLower(a.Title + " " + strings.Join(a.Locations(), " "))
		s.search = append(s.search, head)
		s.text = append(s.text, head+" "+strings.ToLower(visible(a.HTML)))
	}
	return s
}

// Load returns a Service for the run in dir: its ads.jsonl, and its
// boilerplate/repeated.tsv.
func Load(dir string) (*Service, error) {
	path := filepath.Join(dir, "boilerplate", "repeated.tsv")
	boiler, err := boilerplate.Verdicts(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%s: no such file; run the pipeline first (go run ./cmd/pipeline run latest)", path)
	}
	if err != nil {
		return nil, err
	}
	var as []ads.Ad
	for a, err := range ads.File(filepath.Join(dir, "ads.jsonl")) {
		if err != nil {
			return nil, err
		}
		as = append(as, a)
	}
	chunk.UsePlaces(chunk.PlacesOfAds(as))
	return New(as, boiler), nil
}

// Len returns how many distinct ads s has.
func (s *Service) Len() int { return len(s.ads) }

// Found is an ad a search found.
type Found struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Location string `json:"location,omitempty"`
}

// Path returns the path of the ad's page, whatever its ID holds.
func (f Found) Path() string { return "/ads/" + url.PathEscape(f.ID) }

// Find returns up to limit ads: the ad whose ID is q, if there is one;
// then those whose title and place hold every word of q, ignoring case;
// then those whose title, place and text do, as an employer's name is
// only in its text; each in the run's order. An empty q finds none.
func (s *Service) Find(q string, limit int) []Found {
	words := strings.Fields(strings.ToLower(q))
	if len(words) == 0 {
		return nil
	}
	var out []Found
	add := func(i int) {
		a := s.ads[i]
		out = append(out, Found{ID: a.ID, Title: a.Title, Location: strings.Join(a.Locations(), ", ")})
	}
	exact, isID := s.byID[strings.TrimSpace(q)]
	taken := map[int]bool{}
	if isID {
		add(exact)
		taken[exact] = true
	}
	for _, texts := range [][]string{s.search, s.text} {
		for i, text := range texts {
			if len(out) >= limit {
				return out
			}
			if !taken[i] && hasAll(text, words) {
				add(i)
				taken[i] = true
			}
		}
	}
	return out
}

// hasAll reports whether text holds every one of words.
func hasAll(text string, words []string) bool {
	for _, w := range words {
		if !strings.Contains(text, w) {
			return false
		}
	}
	return true
}

// visible returns the text of an ad's HTML, without its tags, its
// entities read, a space between each piece of text.
func visible(src string) string {
	var b strings.Builder
	z := xhtml.NewTokenizer(strings.NewReader(src))
	for {
		switch z.Next() {
		case xhtml.ErrorToken:
			return b.String()
		case xhtml.TextToken:
			b.Write(z.Text())
			b.WriteByte(' ')
		}
	}
}

// Ad returns the ad of an ID, and whether there is one.
func (s *Service) Ad(id string) (ads.Ad, bool) {
	i, ok := s.byID[id]
	if !ok {
		return ads.Ad{}, false
	}
	return s.ads[i], true
}

// Chunk returns an ad's chunks, its boilerplate judged by the run's: as
// the sieve places them, if Sieve was called, or else the chunker. Only
// the sieve's classifier can fail.
func (s *Service) Chunk(a ads.Ad) (chunk.Ad, error) {
	bp := func(t string) bool { return s.boiler[headings.Key(t)] }
	if s.sieve == nil {
		return chunk.OfAd(a, bp), nil
	}
	return s.sieve.OfAd(a, bp)
}

// both returns an ad's page with its chunks as the sieve places them and
// as the chunker does, to show in tabs, the sieve's first (roadmap
// 2026-0079, D11), whichever the service's API gives.
func (s *Service) both(a ads.Ad, why, home string) (page.Ad, error) {
	bp := func(t string) bool { return s.boiler[headings.Key(t)] }
	o := sieve.Options{}
	switch {
	case s.sieve != nil:
		o = *s.sieve
	case s.pages != nil:
		o = *s.pages
	}
	sv, err := o.OfAd(a, bp)
	if err != nil {
		return page.Ad{}, err
	}
	return page.Ad{Ad: a, Chunks: chunk.OfAd(a, bp), Sieved: &sv, Why: why, Home: home}, nil
}

// Sieve makes the service's API place an ad's lines by roadmap
// 2026-0079's sieve (see internal/sieve), as o says, with its classifier
// or not, not the chunker; its pages show both, the sieve's as o says.
// Call it before serving.
func (s *Service) Sieve(o sieve.Options) { s.sieve = &o }

// PagesSieve has the pages' sieve tab place an ad's lines with o, where
// the API gives the chunker's chunks: as the flags ask, not the sieve's
// zero options.
func (s *Service) PagesSieve(o sieve.Options) { s.pages = &o }

// layout matches a tag that lays text out, which makes a pasted
// description HTML rather than plain text.
var layout = regexp.MustCompile(`(?i)</?(p|br|ul|ol|li|div|span|strong|b|em|i|u|h[1-6]|table|tr|td|th)\b[^>]*>`)

// Pasted returns an ad given as a title, a description and a place,
// which may be empty. A description with tags that lay text out is HTML,
// kept as it is; any other is plain text, each line that isn't blank a
// paragraph, escaped.
func Pasted(title, description, location string) ads.Ad {
	a := ads.Ad{ID: PastedID, Title: strings.TrimSpace(title)}
	if l := strings.TrimSpace(location); l != "" {
		a.Location = &l
	}
	if layout.MatchString(description) {
		a.HTML = description
		return a
	}
	var b strings.Builder
	for l := range strings.Lines(description) {
		if l = strings.TrimSpace(l); l != "" {
			b.WriteString("<p>" + html.EscapeString(l) + "</p>")
		}
	}
	a.HTML = b.String()
	return a
}

// A Response is an ad and its chunks, as the API returns them.
type Response struct {
	Ad     ads.Ad   `json:"ad"`
	Chunks chunk.Ad `json:"chunks"`
}

// A Request is an ad to chunk, as the API takes it.
type Request struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Location    string `json:"location"`
}

//go:embed search.html
var files embed.FS

var searchPage = template.Must(template.ParseFS(files, "search.html"))

// pagesTitle names the pages, in each page's link back to the search.
const pagesTitle = "Find an ad"

// pastedWhy is said of a pasted ad on its page.
const pastedWhy = "Pasted. Its boilerplate is the text the run found repeated, word for word: " +
	"a pasted ad's standard text with its own title or place written in, or a few words changed, isn't found."

// Handler returns the service's routes: the API, and the pages.
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ads", s.apiFind)
	mux.HandleFunc("GET /api/ads/{id}", s.apiAd)
	mux.HandleFunc("POST /api/chunk", s.apiChunk)
	mux.HandleFunc("GET /{$}", s.findPage)
	mux.HandleFunc("GET /ads/{id}", s.adPage)
	mux.HandleFunc("POST /paste", s.pastePage)
	return mux
}

func (s *Service) apiFind(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	found := s.Find(q, MaxResults)
	if found == nil {
		found = []Found{} // [] in JSON, not null
	}
	writeJSON(w, http.StatusOK, struct {
		Query string  `json:"query"`
		Ads   []Found `json:"ads"`
	}{q, found})
}

func (s *Service) apiAd(w http.ResponseWriter, r *http.Request) {
	a, ok := s.Ad(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "no ad of that ID")
		return
	}
	s.writeChunks(w, a)
}

// writeChunks writes an ad and its chunks, or the error placing them.
func (s *Service) writeChunks(w http.ResponseWriter, a ads.Ad) {
	c, err := s.Chunk(a)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Response{a, c})
}

func (s *Service) apiChunk(w http.ResponseWriter, r *http.Request) {
	var req Request
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "a JSON object with a title and description: "+err.Error())
		return
	}
	if strings.TrimSpace(req.Description) == "" {
		writeError(w, http.StatusBadRequest, "no description")
		return
	}
	a := Pasted(req.Title, req.Description, req.Location)
	s.writeChunks(w, a)
}

func (s *Service) findPage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	found := s.Find(q, MaxResults)
	writePage(w, func(b io.Writer) error {
		return searchPage.Execute(b, struct {
			Query    string
			Found    []Found
			Max, Ads int
		}{q, found, MaxResults, s.Len()})
	})
}

func (s *Service) adPage(w http.ResponseWriter, r *http.Request) {
	a, ok := s.Ad(r.PathValue("id"))
	if !ok {
		http.Error(w, "no ad of that ID", http.StatusNotFound)
		return
	}
	home := "/"
	if q := r.URL.Query().Get("q"); q != "" {
		home = "/?q=" + url.QueryEscape(q)
	}
	writePage(w, func(b io.Writer) error {
		p, err := s.both(a, "", home)
		if err != nil {
			return err
		}
		return page.Write(b, p, pagesTitle)
	})
}

func (s *Service) pastePage(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(r.PostForm.Get("description")) == "" {
		http.Error(w, "no description", http.StatusBadRequest)
		return
	}
	a := Pasted(r.PostForm.Get("title"), r.PostForm.Get("description"), r.PostForm.Get("location"))
	writePage(w, func(b io.Writer) error {
		p, err := s.both(a, pastedWhy, "/")
		if err != nil {
			return err
		}
		return page.Write(b, p, pagesTitle)
	})
}

// writePage writes a page that write makes, whole, or an error if it
// fails part way.
func writePage(w http.ResponseWriter, write func(io.Writer) error) {
	var b bytes.Buffer
	if err := write(&b); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b.Bytes())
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
	w.WriteHeader(status)
	_, _ = w.Write(b.Bytes())
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, struct {
		Error string `json:"error"`
	}{msg})
}
