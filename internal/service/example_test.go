package service_test

import (
	"fmt"
	"io"
	"net/http/httptest"
	"strings"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/service"
)

// A pasted ad in plain text is escaped, its lines kept.
func ExamplePasted() {
	a := service.Pasted("Chef", "We cook for 200 covers.\nFresh fish & chips daily.", "Leeds")
	fmt.Printf("%s %q\n", a.ID, a.HTML)
	// Output: pasted "We cook for 200 covers.\nFresh fish &amp; chips daily."
}

// The API gives an ad of the run and its chunks: each chunk's kind, and
// what's done with it.
func ExampleService_Handler() {
	s := service.New([]ads.Ad{{ID: "1", Title: "Driver", HTML: "<p>We deliver parcels across the north of England every day.</p>"}})
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/api/ads/1")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, strings.Contains(string(b), `"kind":"title"`), strings.Contains(string(b), `"use":"embed"`))
	// Output: 200 true true
}
