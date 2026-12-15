package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nukopian/jdc-lab/pkg/sieve"
)

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestParseSettings(t *testing.T) {
	s, err := parse(nil, env(nil), io.Discard)
	if err != nil || s.listen != "127.0.0.1:8080" || s.server.MaxAds != 50 || s.server.Try || s.cacheSize != 256 {
		t.Errorf("bare: %+v, %v; want 127.0.0.1:8080, 50 ads, no page, a cache of 256 MiB", s, err)
	}
	// A variable sets its flag's value; a flag given wins over it.
	s, err = parse([]string{"-max-ads", "7"}, env(map[string]string{
		"SIEVE_LISTEN": "0.0.0.0:9000", "SIEVE_MAX_ADS": "20", "SIEVE_TRY": "true", "SIEVE_DEADLINE": "500ms",
	}), io.Discard)
	if err != nil || s.listen != "0.0.0.0:9000" || s.server.MaxAds != 7 || !s.server.Try || s.server.Deadline != 500*time.Millisecond {
		t.Errorf("set: %+v, %v; want 0.0.0.0:9000, 7 ads, the page, 500 ms", s, err)
	}
	for _, c := range []struct {
		args []string
		vars map[string]string
	}{
		{nil, map[string]string{"SIEVE_MAX_ADS": "many"}},
		{nil, map[string]string{"SIEVE_THREADS": "-1"}},
		{[]string{"-max-ads", "0"}, nil},
		{[]string{"-cache-size", "-1"}, nil},
		{[]string{"-grace", "-1s"}, nil},
		{[]string{"-deadline", "20s"}, nil}, // longer than -drain's 10 s
		{[]string{"extra"}, nil},
		{[]string{"-max-ads", "x"}, nil},
		{[]string{"-nosuch"}, nil},
	} {
		_, err := parse(c.args, env(c.vars), io.Discard)
		if d, ok := errors.AsType[*sieve.Diagnostic](err); !ok || d.Code != sieve.InvalidSetting {
			t.Errorf("%v %v: %v, want %v", c.args, c.vars, err, sieve.InvalidSetting)
		}
	}
}

// slow is a classifier that answers its first call, the warm-up, at
// once, and each later one once its gate opens. It counts its closing.
type slow struct {
	calls  atomic.Int32
	asked  chan struct{}
	gate   chan struct{}
	closed atomic.Int32
	fail   bool
}

func (c *slow) Rank(ctx context.Context, _, texts []string) ([][]string, error) {
	if c.fail {
		return nil, errors.New("broken")
	}
	if c.calls.Add(1) > 1 {
		c.asked <- struct{}{}
		select {
		case <-c.gate:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	out := make([][]string, len(texts))
	for i := range out {
		out[i] = []string{"role", "summary", "requirements", "benefits", "boilerplate", "details"}
	}
	return out, nil
}

func (*slow) ID() string { return "slow" }

func (c *slow) loader(settings) (sieve.Options, func() error, error) {
	return sieve.Options{Classifier: c}, func() error { c.closed.Add(1); return nil }, nil
}

// logs is a log that tests can read, safe for sieved's goroutines.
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

// start runs sieved on a free port, with c's classifier, until the
// test stops it; it gives its address, its log, and the func that
// stops it and gives run's error.
func start(t *testing.T, c *slow, args ...string) (string, *logs, func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	l := &logs{}
	addr := make(chan string, 1)
	ran := make(chan error, 1)
	go func() {
		ran <- run(ctx, append([]string{"-listen", "127.0.0.1:0"}, args...), env(nil), l, c.loader, func(a string) { addr <- a })
	}()
	select {
	case a := <-addr:
		return a, l, func() error { cancel(); return <-ran }
	case err := <-ran:
		cancel()
		t.Fatalf("run: %v; log %s", err, l)
	}
	return "", nil, nil
}

// ready waits for sieved at addr to say it is ready.
func ready(t *testing.T, addr string) {
	t.Helper()
	for range 100 {
		r, err := http.Get("http://" + addr + "/v1/ready")
		if err == nil {
			r.Body.Close()
			if r.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("never ready")
}

const body = `{"ads": [{"id": "1", "title": "Picker", "html": "<p>Intro line about the job here today.</p><p><strong>Zzyzx Corner</strong></p><p>We value zzyzx in all that the team does every day.</p>"}], "want": ["chunks"]}`

// On its signal, sieved finishes the request in progress, answering
// it, and only then frees the classifier.
func TestStopsCleanly(t *testing.T) {
	c := &slow{asked: make(chan struct{}, 1), gate: make(chan struct{})}
	addr, l, stop := start(t, c, "-deadline", "5s")
	ready(t, addr)

	answered := make(chan int, 1)
	go func() {
		r, err := http.Post("http://"+addr+"/v1/parse", "application/json", strings.NewReader(body))
		if err != nil {
			answered <- 0
			return
		}
		r.Body.Close()
		answered <- r.StatusCode
	}()
	<-c.asked // the request is in progress
	stopped := make(chan error, 1)
	go func() { stopped <- stop() }()
	// Stopping, it takes no new connections, but the one in progress
	// goes on: the classifier mustn't be closed under it.
	for !strings.Contains(l.String(), sieve.Stopping.String()) {
		time.Sleep(5 * time.Millisecond)
	}
	if n := c.closed.Load(); n != 0 {
		t.Errorf("closed %d times while a request was in progress", n)
	}
	close(c.gate)
	if code := <-answered; code != http.StatusOK {
		t.Errorf("request in progress: %d, want 200", code)
	}
	if err := <-stopped; err != nil {
		t.Errorf("run: %v", err)
	}
	if n := c.closed.Load(); n != 1 {
		t.Errorf("closed %d times, want once", n)
	}
	log := l.String()
	order := []sieve.Code{sieve.Started, sieve.Ready, sieve.Stopping, sieve.Parsed, sieve.Stopped} // answered while draining
	at := 0
	for _, code := range order {
		i := strings.Index(log[at:], code.String())
		if i < 0 {
			t.Fatalf("log %s: want %v in order", log, order)
		}
		at += i
	}
}

// With a grace, sieved says it isn't ready at the signal, but goes on
// taking work until the grace is over, so a load balancer has time to
// stop sending it any.
func TestGrace(t *testing.T) {
	c := &slow{asked: make(chan struct{}, 1), gate: make(chan struct{})}
	close(c.gate)
	addr, l, stop := start(t, c, "-grace", "500ms")
	ready(t, addr)

	stopped := make(chan error, 1)
	go func() { stopped <- stop() }()
	for !strings.Contains(l.String(), sieve.Stopping.String()) {
		time.Sleep(5 * time.Millisecond)
	}
	r, err := http.Get("http://" + addr + "/v1/ready")
	if err != nil {
		t.Fatalf("ready in the grace: %v", err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("ready in the grace: %d, want 503", r.StatusCode)
	}
	// Not ready doesn't mean refusing: work sent in the grace is done.
	r, err = http.Post("http://"+addr+"/v1/parse", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("parse in the grace: %v", err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusOK {
		t.Errorf("parse in the grace: %d, want 200", r.StatusCode)
	}
	select {
	case err := <-stopped:
		t.Fatalf("stopped in the grace: %v", err)
	default:
	}
	if err := <-stopped; err != nil {
		t.Errorf("run: %v", err)
	}
}

func TestWarmUpFailed(t *testing.T) {
	c := &slow{fail: true}
	l := &logs{}
	err := run(context.Background(), []string{"-listen", "127.0.0.1:0"}, env(nil), l, c.loader, nil)
	if d, ok := errors.AsType[*sieve.Diagnostic](err); !ok || d.Code != sieve.WarmUpFailed {
		t.Errorf("%v, want %v", err, sieve.WarmUpFailed)
	}
	if !strings.Contains(l.String(), sieve.WarmUpFailed.String()) {
		t.Errorf("log %s: want %v", l, sieve.WarmUpFailed)
	}
}

func TestCantListen(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	c := &slow{}
	err = run(context.Background(), []string{"-listen", ln.Addr().String()}, env(nil), io.Discard, c.loader, nil)
	if d, ok := errors.AsType[*sieve.Diagnostic](err); !ok || d.Code != sieve.CantListen {
		t.Errorf("%v, want %v", err, sieve.CantListen)
	}
}

// Telemetry is off unless an OTLP endpoint is set.
func TestTelemetryOff(t *testing.T) {
	stop, err := telemetry(context.Background(), env(nil), nil)
	if err != nil {
		t.Fatal(err)
	}
	stop()
}

func TestMemoryLimit(t *testing.T) {
	none := func(string) string { return "" }
	set := func(k string) string {
		if k == "GOMEMLIMIT" {
			return "1GiB"
		}
		return ""
	}
	for _, c := range []struct {
		size   int
		getenv func(string) string
		want   int64
		ok     bool
	}{
		{256, none, 384 << 20, true},
		{1, none, 129 << 20, true},
		{0, none, 0, false},  // no cache, no limit
		{256, set, 0, false}, // GOMEMLIMIT's own
	} {
		if n, ok := memoryLimit(c.size, c.getenv); n != c.want || ok != c.ok {
			t.Errorf("memoryLimit(%d) = %d, %v; want %d, %v", c.size, n, ok, c.want, c.ok)
		}
	}
}
