package sieve_test

import (
	"fmt"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/sieve"
)

func ExampleOfAd() {
	a := sieve.OfAd(ads.Ad{ID: "1", Title: "Welder", HTML: "<p>We're hiring a welder in Leeds.</p>"}, func(string) bool { return false })
	for _, c := range a.Chunks {
		fmt.Printf("%s (%s): %s\n", c.Kind, c.Use, c.Text)
	}
	// Output:
	// title (embed): Welder
	// summary (embed): Summary
	// We're hiring a welder in Leeds.
}
