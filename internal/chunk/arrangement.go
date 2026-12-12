package chunk

import (
	"slices"

	"github.com/nukopian/jdc-lab/internal/facts"
)

// arrangementless returns fs, as facts.Find reads a line, without remote
// and hybrid, which arrangements reads.
func arrangementless(fs []facts.Fact) []facts.Fact {
	return slices.DeleteFunc(fs, func(f facts.Fact) bool {
		return f.Kind == "pattern" && (f.Values["value"] == "remote" || f.Values["value"] == "hybrid")
	})
}
