package service_test

import (
	"fmt"
	"io"
	"net/http/httptest"
	"strings"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/service"
)

// A pasted ad in plain text becomes a paragraph a line.
func ExamplePasted() {
	a := service.Pasted("Chef", "We cook for 200 covers.\nFresh fish daily.", "Leeds")
	fmt.Println(a.ID, a.HTML)
	// Output: pasted <p>We cook for 200 covers.</p><p>Fresh fish daily.</p>
}

// The API chunks a pasted ad: each chunk's kind, and what's done with it.
func ExampleService_Handler() {
	s := service.New([]ads.Ad{{ID: "1", Title: "Chef", HTML: "<p>We cook.</p>"}}, nil)
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()

	body := `{"title": "Driver", "description": "We deliver parcels across the north of England every day."}`
	resp, err := srv.Client().Post(srv.URL+"/api/chunk", "application/json", strings.NewReader(body))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, strings.Contains(string(b), `"kind":"title"`), strings.Contains(string(b), `"use":"embed"`))
	// Output: 200 true true
}
