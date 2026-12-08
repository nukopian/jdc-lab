// Package judgepage writes a page to judge lines of ads on, by hand and
// offline: each line with only its ad's title and its section's heading,
// and for a sentence, its paragraph,
// a kind of docs/KINDS.md's to pick for it, or can't tell, and a note.
// The judgements are kept in the browser as they're made, and downloaded
// as JSON lines, one {"id", "kind", "note"?, "date"} a line, when done.
// The page shows nothing of what any program made of a line, so the
// judging is blind.
package judgepage

import (
	_ "embed"
	"encoding/json"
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
	// paragraph a sentence to judge was taken from.
	Context string `json:"context,omitempty"`
}

// Write writes the page to path: title heads it, key names where the
// browser keeps its judgements, so two pages' don't mix, and file is the
// name it downloads them as. Its data is JSON, which encoding/json writes
// with <, > and & escaped, so no text can end the script it's in.
func Write(path, title, key, file string, lines []Line) error {
	data, err := json.Marshal(lines)
	if err != nil {
		return err
	}
	r := strings.NewReplacer("@@TITLE@@", title, "@@KEY@@", key, "@@FILE@@", file)
	out := strings.Replace(r.Replace(page), "@@DATA@@", string(data), 1)
	return os.WriteFile(path, []byte(out), 0o644)
}
