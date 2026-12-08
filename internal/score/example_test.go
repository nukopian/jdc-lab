package score_test

import (
	"fmt"

	"github.com/nukopian/jdc-lab/internal/score"
)

func ExampleSix() {
	for _, k := range []string{"responsibilities", "desirable", "benefits"} {
		fmt.Println(k, "->", score.Six(k))
	}
	// Output:
	// responsibilities -> role
	// desirable -> requirements
	// benefits -> benefits
}
