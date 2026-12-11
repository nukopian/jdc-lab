// Package judgepage writes a page to judge lines of ads on, by hand and
// offline: each line with only its ad's title and its section's heading,
// and for a sentence, its paragraph,
// a choice to pick for it, by default a kind of docs/KINDS.md's or can't
// tell, and a note.
// The judgements are kept in the browser as they're made, and downloaded
// as JSON lines, one {"id", "kind", "note"?, "date"} a line, when done;
// "kind" holds the choice picked, whatever the choices are.
// The page shows nothing of what any program made of a line, so the
// judging is blind.
package judgepage

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

//go:embed page.html
var page string

// A Line is what the page shows of a line.
type Line struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Heading string `json:"heading"`
	Text    string `json:"text"`
	// Context is shown under the text, faintly, if there's any: the
	// paragraph a sentence to judge was taken from, or what Label says.
	Context string `json:"context,omitempty"`
	// Label names the context, "In its paragraph" unless it says
	// otherwise.
	Label string `json:"label,omitempty"`
}

// A Choice is one of the answers the page offers: its name, which the
// judgements record, and the question that helps pick it. A choice named
// "cant_tell" shows as "can't tell".
type Choice struct {
	Name     string
	Question string
}

// MarshalJSON writes a choice as the page reads it, a pair of strings.
func (c Choice) MarshalJSON() ([]byte, error) {
	return json.Marshal([2]string{c.Name, c.Question})
}

// Kinds are the choices Write offers: docs/KINDS.md's eight kinds, and
// can't tell.
var Kinds = []Choice{
	{"summary", "What the job is, at a glance?"},
	{"role", "Describes the job, in prose?"},
	{"responsibilities", "Something the person will do?"},
	{"requirements", "Something the person must have or be?"},
	{"desirable", "Would help, but isn't needed?"},
	{"benefits", "Something the job offers?"},
	{"details", "A term of the job, to filter on?"},
	{"boilerplate", "Would read the same for another job?"},
	{"cant_tell", "Can't tell"},
}

// KindsHelp is the line under the page's title that Write gives. It is
// HTML, as is any help given to WriteChoices.
const KindsHelp = "One kind for each line, as <code>docs/KINDS.md</code> defines them."

// Write writes the page to path, offering Kinds: title heads it, key
// names where the browser keeps its judgements, so two pages' don't mix,
// and file is the name it downloads them as.
func Write(path, title, key, file string, lines []Line) error {
	return WriteChoices(path, title, key, file, KindsHelp, Kinds, lines)
}

// WriteChoices writes the page as Write does, offering choices, at most
// nine, as keys 1 to 9 pick them, with help under its title. Its data is
// JSON, which encoding/json writes with <, > and & escaped, so no text
// can end the script it's in.
func WriteChoices(path, title, key, file, help string, choices []Choice, lines []Line) error {
	if len(choices) == 0 || len(choices) > 9 {
		return fmt.Errorf("judgepage: %d choices, want 1 to 9", len(choices))
	}
	cs, err := json.Marshal(choices)
	if err != nil {
		return err
	}
	data, err := json.Marshal(lines)
	if err != nil {
		return err
	}
	r := strings.NewReplacer("@@TITLE@@", title, "@@KEY@@", key, "@@FILE@@", file, "@@HELP@@", help)
	out := strings.Replace(r.Replace(page), "@@CHOICES@@", string(cs), 1)
	out = strings.Replace(out, "@@DATA@@", string(data), 1)
	return os.WriteFile(path, []byte(out), 0o644)
}
