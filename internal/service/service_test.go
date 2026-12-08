package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sieve"
)

const footer = "Acme Recruitment is acting as an employment agency in relation to this vacancy."

func place(s string) *string { return &s }

// testService has three made-up ads, the first listed twice, as a run's
// ads can be, and the footer they share as boilerplate.
func testService() *Service {
	as := []ads.Ad{
		{ID: "1", Title: "Delivery Driver", Location: place("Leeds"), HTML: "<p>Drive a van on a set route around Leeds every day, no night shifts.</p><p>" + footer + "</p>"},
		{ID: "2", Title: "Night Care Assistant", Location: place("York"), HTML: "<p>Support residents through the night at our care home.</p>"},
		{ID: "3", Title: "HGV Driver", Location: place("Hull"), HTML: "<p>Class 1 driver for trunking runs out of Hull.</p><p>" + footer + "</p>"},
		{ID: "1", Title: "Delivery Driver (again)", HTML: "<p>The same ID, listed again.</p>"},
	}
	return New(as, map[string]bool{headings.Key(footer): true})
}

func TestFind(t *testing.T) {
	s := testService()
	for q, want := range map[string][]string{
		"driver":       {"1", "3"},
		"DRIVER leeds": {"1"},
		"care york":    {"2"},
		"3":            {"3"},
		"":             nil,
		"pilot":        nil,
		// Words of the ad's text find it too, as an employer's name is
		// only there: after the ads whose title and place have them.
		"residents":     {"2"},
		"trunking hull": {"3"},
		"night":         {"2", "1"},
		"agency":        {"1", "3"},
		"<p>":           nil,
	} {
		var got []string
		for _, f := range s.Find(q, 10) {
			got = append(got, f.ID)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Find(%q) = %v, want %v", q, got, want)
		}
	}
	if got := s.Find("driver", 1); len(got) != 1 {
		t.Errorf("Find with a limit of 1: %d ads", len(got))
	}
}

// An ad's ID finds the first ad listed with it.
func TestAd(t *testing.T) {
	s := testService()
	if a, ok := s.Ad("1"); !ok || a.Title != "Delivery Driver" {
		t.Errorf("Ad(1) = %q, %v", a.Title, ok)
	}
	if _, ok := s.Ad("9"); ok {
		t.Error("Ad(9) found")
	}
}

func TestPasted(t *testing.T) {
	plain := Pasted("Chef", "We cook for 200 covers a night.\n\n  Fish & chips <fresh> daily.  \n", "")
	if want := "<p>We cook for 200 covers a night.</p><p>Fish &amp; chips &lt;fresh&gt; daily.</p>"; plain.HTML != want {
		t.Errorf("plain text: HTML = %q, want %q", plain.HTML, want)
	}
	if plain.ID != PastedID || plain.Title != "Chef" || plain.Location != nil {
		t.Errorf("plain text: %+v", plain)
	}
	html := Pasted("Chef", "<p>We cook.</p><ul><li>Prep</li></ul>", "Leeds")
	if html.HTML != "<p>We cook.</p><ul><li>Prep</li></ul>" {
		t.Errorf("HTML: kept as %q", html.HTML)
	}
	if html.Location == nil || *html.Location != "Leeds" {
		t.Errorf("HTML: Location = %v", html.Location)
	}
}

// A pasted ad's chunks are what cmd/chunk makes of the same HTML.
func TestChunkPasted(t *testing.T) {
	s := testService()
	a := Pasted("Driver", "<p>Drive a van around Leeds.</p><p>"+footer+"</p>", "")
	want := chunk.OfAd(a, func(t string) bool { return t == footer })
	if got, err := s.Chunk(a); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Chunk = %+v\nwant %+v", got, want)
	}
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
	return w
}

func TestAPI(t *testing.T) {
	h := testService().Handler()

	w := get(t, h, "/api/ads?q=driver")
	var found struct {
		Query string  `json:"query"`
		Ads   []Found `json:"ads"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &found) != nil || len(found.Ads) != 2 || found.Ads[0].Location != "Leeds" {
		t.Errorf("GET /api/ads?q=driver: %d %s", w.Code, w.Body)
	}

	w = get(t, h, "/api/ads/1")
	var one Response
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &one) != nil || one.Ad.ID != "1" || len(one.Chunks.Chunks) == 0 {
		t.Errorf("GET /api/ads/1: %d %s", w.Code, w.Body)
	}
	if !strings.Contains(w.Body.String(), `"kind":"boilerplate"`) {
		t.Errorf("GET /api/ads/1: no boilerplate chunk for its footer: %s", w.Body)
	}

	if w = get(t, h, "/api/ads/9"); w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), `"error"`) {
		t.Errorf("GET /api/ads/9: %d %s", w.Code, w.Body)
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/chunk",
		strings.NewReader(`{"title": "Chef", "description": "We cook for 200 covers.", "location": "York"}`)))
	var pasted Response
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &pasted) != nil || pasted.Ad.ID != PastedID || pasted.Chunks.Title != "Chef" {
		t.Errorf("POST /api/chunk: %d %s", w.Code, w.Body)
	}

	for _, body := range []string{`not json`, `{"title": "Chef"}`} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/chunk", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("POST /api/chunk %s: %d, want 400", body, w.Code)
		}
	}
}

func TestPages(t *testing.T) {
	h := testService().Handler()

	w := get(t, h, "/?q=driver")
	for _, want := range []string{`href="/ads/1?q=driver"`, `href="/ads/3?q=driver"`, `Delivery Driver`, `method="post" action="/paste"`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("GET /?q=driver lacks %s", want)
		}
	}
	// A search of two words is linked to once, encoded once: its ad's page
	// links back to the same search.
	if w := get(t, h, "/?q=driver+leeds"); !strings.Contains(w.Body.String(), `href="/ads/1?q=driver%20leeds"`) {
		t.Errorf("GET /?q=driver+leeds: its link lacks the search, encoded once")
	}
	if w := get(t, h, "/ads/1?q=driver%20leeds"); !strings.Contains(w.Body.String(), `<a href="/?q=driver&#43;leeds">`) {
		t.Errorf("GET /ads/1?q=driver%%20leeds: doesn't link back to the search")
	}
	if strings.Contains(w.Body.String(), "Night Care Assistant") {
		t.Error("GET /?q=driver lists an ad it shouldn't")
	}

	w = get(t, h, "/ads/1?q=driver")
	for _, want := range []string{`<a href="/?q=driver">`, `Drive a van on a set route`, `class="chunk boilerplate"`} {
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), want) {
			t.Errorf("GET /ads/1: %d, lacks %s", w.Code, want)
		}
	}
	if w = get(t, h, "/ads/9"); w.Code != http.StatusNotFound {
		t.Errorf("GET /ads/9: %d", w.Code)
	}

	form := url.Values{"title": {"Chef"}, "description": {"We cook <fresh> food."}, "location": {""}}
	w = httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/paste", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(w, r)
	for _, want := range []string{`We cook &lt;fresh&gt; food.`, `<a href="/">`, `pasted`} {
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), want) {
			t.Errorf("POST /paste: %d, lacks %s", w.Code, want)
		}
	}
}

// An ad's ID is any string, so a link to it escapes what a URL would read
// as markup, and the link finds the ad.
func TestLinkToAnyID(t *testing.T) {
	const id = "job.a/b?c#d e"
	h := New([]ads.Ad{{ID: id, Title: "Chef", HTML: "<p>We cook.</p>"}}, nil).Handler()
	const link = "/ads/job.a%2Fb%3Fc%23d%20e?q=chef"
	if w := get(t, h, "/?q=chef"); !strings.Contains(w.Body.String(), `href="`+link+`"`) {
		t.Errorf("GET /?q=chef lacks a link to %s", link)
	}
	if w := get(t, h, link); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "We cook.") {
		t.Errorf("GET %s: %d, want the ad", link, w.Code)
	}
}

func TestSievePlacesTheLines(t *testing.T) {
	a := ads.Ad{ID: "1", Title: "Welder", HTML: "<p>We're hiring a welder in Leeds.</p>"}
	s := New([]ads.Ad{a}, nil)
	bySieve := func(c chunk.Ad) bool {
		return strings.HasPrefix(c.Chunks[len(c.Chunks)-1].PlacedBy, "the sieve")
	}
	if c, _ := s.Chunk(a); bySieve(c) {
		t.Fatal("the sieve placed the lines before Sieve was called")
	}
	s.Sieve(sieve.Options{})
	if c, _ := s.Chunk(a); !bySieve(c) {
		t.Errorf("after Sieve, the last chunk is %+v, want one the sieve placed", c.Chunks[len(c.Chunks)-1])
	}
}
