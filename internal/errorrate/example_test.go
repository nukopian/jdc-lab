package errorrate_test

import (
	"fmt"
	"math/rand/v2"

	"github.com/nukopian/jdc-lab/internal/errorrate"
)

// Lines are drawn from each pool, embedded and left out, and mixed; the
// details' lines are in neither, as their facts are drawn instead.
func ExampleDrawLines() {
	lines := []errorrate.Line{
		{ID: "1:1", Kind: "summary"},
		{ID: "1:2", Kind: "role"},
		{ID: "1:3", Kind: "details"},
		{ID: "1:4", Kind: "boilerplate"},
	}
	drawn := errorrate.DrawLines(lines, 1, rand.New(rand.NewPCG(7, 7)))
	fmt.Println(len(drawn))
	for _, p := range []string{"summary", "boilerplate", "details"} {
		fmt.Printf("%s: %q\n", p, errorrate.PoolOf(p))
	}
	// Output:
	// 2
	// summary: "embedded"
	// boilerplate: "left out"
	// details: ""
}
