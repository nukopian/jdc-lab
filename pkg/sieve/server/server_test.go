package server_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"

	"github.com/nukopian/jdc-lab/pkg/sieve"
	"github.com/nukopian/jdc-lab/pkg/sieve/server"
)

const html = `<p><strong>Warehouse Operative</strong></p>
<p>We are looking for a Warehouse Operative to join our busy team in Leeds.</p>
<p><strong>Responsibilities</strong></p>
<ul><li>Picking and packing orders</li></ul>
<p><strong>Requirements</strong></p>
<ul><li>A forklift licence</li></ul>
<p><strong>Benefits</strong></p>
<ul><li>£12.50 per hour</li></ul>`

// left is an ad whose rules leave a line for the classifier.
const left = `<p>Intro line about the job here today.</p><p><strong>Zzyzx Corner</strong></p><p>We value zzyzx in all that the team does every day.</p>`

// blocking is a classifier that calls each line the role, once it may:
// it waits for its gate to open, or the context to end.
type blocking struct {
	asked chan struct{} // a value each time it's asked
	gate  chan struct{} // closed to let it answer
}

func (b blocking) Rank(ctx context.Context, _, texts []string) ([][]string, error) {
	b.asked <- struct{}{}
	select {
	case <-b.gate:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	out := make([][]string, len(texts))
	for i := range out {
		out[i] = []string{"role", "summary", "requirements", "benefits", "boilerplate", "details"}
	}
	return out, nil
}

func (blocking) ID() string { return "blocking" }

// logs is a log that tests can read, safe for the server's goroutines.
type logs struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logs) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *logs) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// serve gives a ready server for a sieve with classifier c, if not nil,
// and the options o, and its log.
func serve(t *testing.T, c sieve.Classifier, o server.Options) (*server.Server, *logs) {
	t.Helper()
	l := &logs{}
	o.Logger = slog.New(slog.NewJSONHandler(l, nil))
	s, err := sieve.New(sieve.Options{Classifier: c, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	h := server.New(s, o)
	h.SetReady(true, "")
	return h, l
}

func post(h http.Handler, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/parse", strings.NewReader(body)))
	return w
}

func request(ads ...sieve.Ad) string {
	b, err := json.Marshal(sieve.Request{Ads: ads, Want: sieve.Artefacts})
	if err != nil {
		panic(err)
	}
	return string(b)
}

// code gives the code of an answer that failed whole.
func code(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var e server.Error
	if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil {
		t.Fatalf("%d %q: %v", w.Code, w.Body, err)
	}
	return e.Code
}

func TestParse(t *testing.T) {
	h, l := serve(t, nil, server.Options{})
	w := post(h, request(sieve.Ad{ID: "1", Title: "Warehouse Operative", HTML: html}, sieve.Ad{ID: "2"}))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%d %s: want 200 and JSON", w.Code, w.Header().Get("Content-Type"))
	}
	var res sieve.Result
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Ads) != 2 || res.Ads[0].Status != sieve.OK || res.Ads[1].Code != sieve.Unparseable.String() {
		t.Errorf("%s: want the first ok, the second %v", w.Body, sieve.Unparseable)
	}
	if res.Ads[0].Totals == nil || !strings.Contains(res.Ads[0].Text, "forklift") {
		t.Errorf("first ad %+v: want its text and totals", res.Ads[0])
	}
	if !strings.Contains(l.String(), sieve.Parsed.String()) {
		t.Errorf("log %q: want %v", l, sieve.Parsed)
	}
}

func TestHealthAndReady(t *testing.T) {
	s, err := sieve.New(sieve.Options{Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	h := server.New(s, server.Options{Logger: slog.New(slog.DiscardHandler)})
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}
	if w := get("/health"); w.Code != http.StatusNoContent {
		t.Errorf("/health: %d, want 204", w.Code)
	}
	for _, why := range []string{"starting", "stopping"} {
		if why == "stopping" {
			h.SetReady(false, why)
		}
		if w := get("/v1/ready"); w.Code != http.StatusServiceUnavailable || code(t, w) != sieve.NotReady.String() || !strings.Contains(w.Body.String(), why) {
			t.Errorf("%s: /v1/ready %d %s, want 503 %v", why, w.Code, w.Body, sieve.NotReady)
		}
		if w := post(h, request(sieve.Ad{ID: "1", HTML: html})); w.Code != http.StatusServiceUnavailable || code(t, w) != sieve.NotReady.String() {
			t.Errorf("%s: /v1/parse %d %s, want 503 %v", why, w.Code, w.Body, sieve.NotReady)
		}
		h.SetReady(true, "")
		if w := get("/v1/ready"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), s.Version()) {
			t.Errorf("ready: /v1/ready %d %s, want 200 and the version", w.Code, w.Body)
		}
	}
	// Stopping, it says it isn't ready, but takes the work it's sent.
	h.Stopping()
	if w := get("/v1/ready"); w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "stopping") {
		t.Errorf("Stopping: /v1/ready %d %s, want 503, stopping", w.Code, w.Body)
	}
	if w := post(h, request(sieve.Ad{ID: "1", HTML: html})); w.Code != http.StatusOK {
		t.Errorf("Stopping: /v1/parse %d %s, want 200", w.Code, w.Body)
	}
}

func TestTry(t *testing.T) {
	h, _ := serve(t, nil, server.Options{Try: true})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "/v1/parse") {
		t.Errorf("/ with Try: %d, want 200 and the page", w.Code)
	}
}

// A request that can't be read fails whole, with its code's status.
func TestInvalid(t *testing.T) {
	h, _ := serve(t, nil, server.Options{MaxAds: 2, MaxAdChars: 100, MaxBody: 1000})
	ad := sieve.Ad{ID: "1", HTML: "<p>A line.</p>"}
	long := sieve.Ad{ID: "2", HTML: strings.Repeat("é", 101)}
	for _, c := range []struct {
		name, body string
		status     int
		code       sieve.Code
	}{
		{"not JSON", "ads", 400, sieve.InvalidRequest},
		{"a field unknown", `{"ads": [{"id": "1", "html": "x"}], "want": ["text"], "wants": []}`, 400, sieve.InvalidRequest},
		{"two requests", request(ad) + request(ad), 400, sieve.InvalidRequest},
		{"no ads", `{"ads": [], "want": ["text"]}`, 400, sieve.InvalidRequest},
		{"too many ads", request(ad, ad, ad), 400, sieve.InvalidRequest},
		{"an ad too long", request(ad, long), 400, sieve.InvalidRequest},
		{"a body too large", request(sieve.Ad{ID: "3", HTML: strings.Repeat("x", 1000)}), 413, sieve.BodyTooLarge},
	} {
		w := post(h, c.body)
		if w.Code != c.status || code(t, w) != c.code.String() {
			t.Errorf("%s: %d %s, want %d %v", c.name, w.Code, w.Body, c.status, c.code)
		}
	}
}

// Past MaxInFlight requests at once, a request waits a little, then is
// shed with SIV503E and Retry-After, rather than queued.
func TestShed(t *testing.T) {
	c := blocking{asked: make(chan struct{}, 1), gate: make(chan struct{})}
	h, _ := serve(t, c, server.Options{MaxInFlight: 1, Wait: 20 * time.Millisecond})
	first := make(chan *httptest.ResponseRecorder)
	go func() { first <- post(h, request(sieve.Ad{ID: "1", HTML: left})) }()
	<-c.asked // the first is in progress, holding the one slot

	start := time.Now()
	w := post(h, request(sieve.Ad{ID: "2", HTML: left}))
	if w.Code != http.StatusServiceUnavailable || code(t, w) != sieve.Busy.String() || w.Header().Get("Retry-After") == "" {
		t.Errorf("second at once: %d %s, Retry-After %q; want 503 %v with Retry-After", w.Code, w.Body, w.Header().Get("Retry-After"), sieve.Busy)
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("shed after %s, want about the wait, 20 ms", took)
	}
	close(c.gate)
	if w := <-first; w.Code != http.StatusOK {
		t.Errorf("first: %d %s, want 200", w.Code, w.Body)
	}
	// The slot is free again.
	if w := post(h, request(sieve.Ad{ID: "3", HTML: left})); w.Code != http.StatusOK {
		t.Errorf("third, after: %d %s, want 200", w.Code, w.Body)
	}
}

// At the server's deadline the work stops, and the ads not reached say
// so, to be sent again; the answer is still 200, with their statuses.
func TestDeadline(t *testing.T) {
	c := blocking{asked: make(chan struct{}, 1), gate: make(chan struct{})}
	h, _ := serve(t, c, server.Options{Deadline: 50 * time.Millisecond})
	w := post(h, request(sieve.Ad{ID: "1", HTML: left}))
	var res sieve.Result
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("%d %s: %v", w.Code, w.Body, err)
	}
	if w.Code != http.StatusOK || res.Ads[0].Status != sieve.NotReached || res.Ads[0].Code != sieve.DeadlineReached.String() {
		t.Errorf("%d %s: want 200, the ad not reached, %v", w.Code, w.Body, sieve.DeadlineReached)
	}
}

// A caller that hangs up stops the work, and gets no answer, as no one
// is left to read it; the log says SIV499I, not SIV504E.
func TestCallerGone(t *testing.T) {
	c := blocking{asked: make(chan struct{}, 1), gate: make(chan struct{})}
	h, l := serve(t, c, server.Options{})
	ctx, cancel := context.WithCancel(context.Background())
	r := httptest.NewRequest(http.MethodPost, "/v1/parse", strings.NewReader(request(sieve.Ad{ID: "1", HTML: left}))).WithContext(ctx)
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { h.ServeHTTP(w, r); close(done) }()
	<-c.asked
	cancel()
	<-done
	if w.Body.Len() != 0 {
		t.Errorf("caller gone: answered %d %s, want nothing", w.Code, w.Body)
	}
	if !strings.Contains(l.String(), sieve.CallerGone.String()) {
		t.Errorf("log %q: want %v", l, sieve.CallerGone)
	}
}

// A caller's traceparent joins the server's work to its trace, which
// the logs name.
func TestTraceparent(t *testing.T) {
	was := otel.GetTextMapPropagator()
	otel.SetTextMapPropagator(propagation.TraceContext{})
	defer otel.SetTextMapPropagator(was)
	h, l := serve(t, nil, server.Options{})
	r := httptest.NewRequest(http.MethodPost, "/v1/parse", strings.NewReader(request(sieve.Ad{ID: "1", HTML: html})))
	r.Header.Set("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	h.ServeHTTP(httptest.NewRecorder(), r)
	if !strings.Contains(l.String(), `"trace_id":"4bf92f3577b34da6a3ce929d0e0e4736"`) {
		t.Errorf("log %q: want the caller's trace id", l)
	}
}

// A caller that sends its body slowly holds a slot no longer than the
// deadline, so a few slow callers can't shed everyone else for the
// server's read timeout; it is answered 408, SIV408E.
func TestSlowBody(t *testing.T) {
	h, _ := serve(t, nil, server.Options{MaxInFlight: 1, Wait: 10 * time.Millisecond, Deadline: 100 * time.Millisecond})
	srv := httptest.NewServer(h)
	defer srv.Close()
	conn, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// Headers, and the start of a body that never comes.
	fmt.Fprintf(conn, "POST /v1/parse HTTP/1.1\r\nHost: x\r\nContent-Type: application/json\r\nContent-Length: 1000\r\n\r\n{\"ads\": [")
	time.Sleep(20 * time.Millisecond)  // it has the slot
	time.Sleep(200 * time.Millisecond) // past its deadline
	r, err := srv.Client().Post(srv.URL+"/v1/parse", "application/json", strings.NewReader(request(sieve.Ad{ID: "1", HTML: html})))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusOK {
		t.Errorf("after a slow caller's deadline: %d, want 200", r.StatusCode)
	}
	conn.SetReadDeadline(time.Now().Add(time.Second))
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("slow caller: no answer: %v", err)
	}
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusRequestTimeout || !strings.Contains(string(b), sieve.BodyTimedOut.String()) {
		t.Errorf("slow caller: %d %s, want 408 %v", resp.StatusCode, b, sieve.BodyTimedOut)
	}
}

// A connection kept alive serves its next request, however long after
// the last one's deadline it comes.
func TestKeepAlive(t *testing.T) {
	h, _ := serve(t, nil, server.Options{Deadline: 50 * time.Millisecond})
	srv := httptest.NewServer(h)
	defer srv.Close()
	for i := range 2 {
		if i > 0 {
			time.Sleep(150 * time.Millisecond)
		}
		r, err := srv.Client().Post(srv.URL+"/v1/parse", "application/json", strings.NewReader(request(sieve.Ad{ID: "1", HTML: html})))
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		io.Copy(io.Discard, r.Body)
		r.Body.Close()
		if r.StatusCode != http.StatusOK {
			t.Errorf("request %d: %d, want 200", i, r.StatusCode)
		}
	}
}

// A path the server doesn't have, or a method a path doesn't take, is
// answered with a code too, in JSON, as every other failure is.
func TestNotFound(t *testing.T) {
	h, _ := serve(t, nil, server.Options{})
	for _, c := range []struct {
		method, path string
		status       int
		code         sieve.Code
		allow        string
	}{
		{http.MethodGet, "/v2/parse", 404, sieve.NotFound, ""},
		{http.MethodGet, "/", 404, sieve.NotFound, ""}, // no page without Try
		{http.MethodGet, "/v1/parse", 405, sieve.MethodNotAllowed, "POST"},
		{http.MethodPost, "/health", 405, sieve.MethodNotAllowed, "GET, HEAD"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(c.method, c.path, nil))
		if w.Code != c.status || code(t, w) != c.code.String() || w.Header().Get("Allow") != c.allow {
			t.Errorf("%s %s: %d %s, Allow %q; want %d %v, Allow %q", c.method, c.path, w.Code, w.Body, w.Header().Get("Allow"), c.status, c.code, c.allow)
		}
	}
}
