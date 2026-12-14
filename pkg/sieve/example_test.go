package sieve_test

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/nukopian/jdc-lab/pkg/sieve"
)

// A sieve on rules alone, asked for an ad's text and facts.
func Example() {
	s, err := sieve.New(sieve.Options{Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		panic(err)
	}
	res, err := s.Parse(context.Background(), sieve.Request{
		Ads: []sieve.Ad{{
			ID:    "1",
			Title: "Warehouse Operative",
			HTML: `<p>We are looking for a Warehouse Operative to join our team in Leeds.</p>
<p><strong>Requirements</strong></p><ul><li>A forklift licence</li></ul>
<p><strong>Benefits</strong></p><ul><li>£12.50 per hour</li></ul>`,
		}},
		Want: []sieve.Artefact{sieve.Text, sieve.Facts},
	})
	if err != nil {
		panic(err)
	}
	a := res.Ads[0]
	fmt.Println(a.Status)
	fmt.Println(a.Text)
	for _, f := range a.Facts {
		fmt.Println(f.Kind, f.Values["min"], f.Values["period"])
	}
	// Output:
	// ok
	// Warehouse Operative
	//
	// We are looking for a Warehouse Operative to join our team in Leeds.
	//
	// Essential
	//
	// - A forklift licence
	//
	// - £12.50 per hour
	// pay 12.5 hour
}
