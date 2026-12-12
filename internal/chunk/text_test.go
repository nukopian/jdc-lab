package chunk

import (
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/facts"
)

func TestWriteText(t *testing.T) {
	a := Ad{ID: "1", Title: "Driver", Tokens: 20, Embedded: 15, Unclassified: 0, Chunks: []Chunk{
		{Kind: "summary", Use: Embed, Tokens: 15, PlacedBy: "nothing before it", Text: "We're hiring.\nDrive."},
		{Kind: "details", Use: Metadata, Tokens: 5, PlacedBy: "lines of facts", Text: "Pay: £30,000",
			Fields: []Field{{Label: "Pay", Value: "£30,000"}}},
	}}
	var b strings.Builder
	if err := a.WriteText(&b); err != nil {
		t.Fatal(err)
	}
	want := `Driver · 1
about 20 tokens in all; 15 embedded (75%), 0 unclassified (0%)

[1] summary · embed · about 15 tokens
    placed by nothing before it
    | We're hiring.
    | Drive.

[2] details · metadata · about 5 tokens
    placed by lines of facts
    | Pay: £30,000
    field Pay: £30,000

`
	if got := b.String(); got != want {
		t.Errorf("WriteText:\n%s\nwant:\n%s", got, want)
	}
}

// A details chunk of facts alone, as the checks read from all of an ad
// make, shows its facts, not nothing (the wash-up of 2026-12-12).
func TestWriteTextShowsFacts(t *testing.T) {
	a := Ad{ID: "1", Title: "Driver", Chunks: []Chunk{{Kind: "details", Use: Metadata, PlacedBy: "the sieve",
		Facts: []facts.Fact{{Kind: "check", Text: "enhanced DBS", Values: map[string]string{"check": "DBS", "level": "enhanced"}}}}}}
	var b strings.Builder
	if err := a.WriteText(&b); err != nil {
		t.Fatal(err)
	}
	if want := "    fact check: enhanced DBS (check: DBS, level: enhanced)\n"; !strings.Contains(b.String(), want) {
		t.Errorf("WriteText lacks %q:\n%s", want, b.String())
	}
}
