package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocal(t *testing.T) {
	for addr, ok := range map[string]bool{
		"127.0.0.1:8060": true, "localhost:8060": true, "[::1]:8060": true, "127.0.0.2:80": true,
		":8060": false, "0.0.0.0:8060": false, "192.168.1.20:8060": false, "example.com:80": false, "8060": false,
	} {
		if err := local(addr); (err == nil) != ok {
			t.Errorf("local(%q) = %v, want ok %v", addr, err, ok)
		}
	}
}

// A request for another host's name is refused, though it came to this
// machine: a web page can point a name of its own at 127.0.0.1 and read
// what's served there as if it were its own (DNS rebinding).
func TestLocalOnly(t *testing.T) {
	h := localOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	for host, want := range map[string]int{
		"127.0.0.1:8060": http.StatusOK, "localhost:8060": http.StatusOK, "[::1]:8060": http.StatusOK,
		"localhost": http.StatusOK, "127.0.0.1": http.StatusOK, "[::1]": http.StatusOK,
		"evil.example": http.StatusForbidden, "evil.example:8060": http.StatusForbidden,
		"localhost.evil.example:8060": http.StatusForbidden, "": http.StatusForbidden,
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("Host %q: %d, want %d", host, w.Code, want)
		}
	}
}
