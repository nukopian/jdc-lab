package sieve

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// The rules of the strapline step (roadmap 2026-0089).
const (
	ByStraplineTitle = "the title, a strapline's first piece (2026-0089)"
	ByStraplinePay   = "pay in a strapline, a benefit (2026-0089)"
	ByStraplinePerk  = "a perk joined to a strapline's pay by \"+\", a benefit (2026-0089)"
	ByStraplineTerms = "a start or a contract's length in a strapline, a term (2026-0089)"
)

// straplineTerms finds a strapline's piece that states when the job
// starts or how long it lasts, a term of the job, which the facts don't
// read: "ASAP Start", "Starts Tuesday 6 October", "Long Term", "6 months".
var straplineTerms = regexp.MustCompile(`(?i)^(?:.*\b(?:start|starts|starting)\b.*|asap|immediate(?:ly)?|long[ -]term|short[ -]term|ongoing|\d+(?:\s*-\s*\d+)?\s*(?:day|week|month|year)s?(?:\s+(?:contract|assignment|placement|role))?)$`)

// straplineTermWords is the most words a piece of terms may have.
const straplineTermWords = 5

// straplineLines is how many of an ad's first lines may be a strapline.
const straplineLines = 3

// straplineMarks are the marks a strapline's pieces are joined by (D1):
// a cleaned en or em dash between words is " -- ". " / " is one too where
// a line has it twice or more (slashMarks); once, it's the title made
// longer ("HGV Technician / HGV Mechanic"), and unspaced, "Temp/Perm",
// an alternation, never a mark.
var straplineMarks = []string{" | ", " + ", " -- ", " - "}

// slashMarks is how many times " / " must come in a line to be a mark.
const slashMarks = 2

// A piece is a part of a strapline, and the mark before it, "" for the
// first.
type piece struct {
	text, mark string
}

// strapline splits a line atop the ad that opens with the job's title and
// holds pay into its pieces (roadmap 2026-0089, D1): the title, then the
// rest at each of straplineMarks, but not inside a fact, so a range of pay
// ("£45,000 - £50,000") stays whole. A line that followed the title, which
// the headings stage split off (afterTitle), is the rest alone, with no
// title piece. It returns nil for any other line, or one of one piece.
//
// A marked line, of pieces between bars with label symbols among them
// (2026-0027, D1) or all in bold (2026-0042), split wherever it is, needs
// no title or pay: if it opens with the title, the title is a piece; if
// not, there is no title piece.
func strapline(text, title string, afterTitle, marked bool) []piece {
	title = strings.TrimSpace(title)
	titled := opensWith(text, title)
	if marked && !titled {
		afterTitle = true // no title piece
	}
	if !afterTitle && !titled {
		return nil // most lines: asked before the facts are read
	}
	fs := facts.Find(text)
	if !marked && (!hasPay(fs) || strings.Contains(text, ". ") || strings.HasSuffix(strings.TrimSpace(text), ".")) {
		return nil // no pay, or prose that opens with the title
	}
	marks := straplineMarks
	slashed := strings.Count(text, " / ") >= slashMarks
	if slashed {
		marks = append(slices.Clone(marks), " / ")
	}
	if afterTitle {
		title = ""
	} else if next, _ := utf8.DecodeRuneInString(text[len(title):]); unicode.IsLetter(next) || unicode.IsDigit(next) {
		return nil // the title made longer: "Sales Engineers"
	} else if !slashed && strings.HasPrefix(strings.TrimSpace(text[len(title):]), "/") {
		return nil // or with a slash: "HGV Technician / HGV Mechanic"
	}
	// The runes no split may fall inside: each fact's.
	inFact := make([]bool, utf8.RuneCountInString(text)+1)
	for _, f := range fs {
		for i := f.From; i < f.From+utf8.RuneCountInString(f.Text) && i < len(inFact); i++ {
			inFact[i] = true
		}
	}
	var ps []piece
	if title != "" {
		ps = append(ps, piece{text: text[:len(title)]})
	}
	rest, mark := text[len(title):], ""
	// The rest opens with a mark, or a space: "Sales Engineer Birmingham".
	if m := markAt(rest, marks); m != "" {
		rest, mark = rest[len(m):], m
	}
	at := utf8.RuneCountInString(text) - utf8.RuneCountInString(rest) // rest's first rune, in text
	start := 0
	for i := 0; i < len(rest); {
		m := markAt(rest[i:], marks)
		runeAt := at + utf8.RuneCountInString(rest[:i])
		if m != "" && !inFact[runeAt] {
			ps = append(ps, piece{text: rest[start:i], mark: mark})
			mark = m
			i += len(m)
			start = i
			continue
		}
		_, n := utf8.DecodeRuneInString(rest[i:])
		i += n
	}
	ps = append(ps, piece{text: rest[start:], mark: mark})
	var out []piece
	for _, p := range ps {
		p.text = strings.TrimSpace(strings.Trim(strings.TrimSpace(p.text), "|-+/"))
		if p.text != "" {
			out = append(out, p)
		}
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// opensWith reports whether text opens with title, ignoring case, and
// goes on past it.
func opensWith(text, title string) bool {
	return title != "" && len(text) > len(title) && strings.EqualFold(text[:len(title)], title)
}

// markAt returns the mark of marks s opens with, or "".
func markAt(s string, marks []string) string {
	for _, m := range marks {
		if strings.HasPrefix(s, m) {
			return m
		}
	}
	return ""
}

// splitStraplines replaces each strapline among an ad's first lines with
// its pieces, each a line of its own, and places those D2 settles: the
// title is the title again, left out; a piece with pay, or a perk joined
// to it by "+", the benefits; a place the details; and a first piece
// made only of the title's words, once it's none of those, the title in
// short, left out too. The rest are left to
// the steps that follow, which place the job's terms in the details and
// the rest of the ad's opening in the summary.
func splitStraplines(ls []Line, title string, places chunk.Places) []Line {
	var out []Line
	for _, l := range ls {
		ps := []piece(nil)
		switch {
		case l.strapline:
			ps = strapline(l.Text, title, l.afterTitle, true)
		case l.part < straplineLines && !l.item && l.Section == sections.Summary:
			ps = strapline(l.Text, title, l.afterTitle, false)
		}
		if ps == nil {
			out = append(out, l)
			continue
		}
		for k, p := range ps {
			t := l
			t.Text, t.Sentence, t.Kind, t.By, t.piece = p.text, k+1, Uncategorised, "", true
			first := k == 0 && ps[0].mark == "" && !l.afterTitle
			switch fs := facts.Find(p.text); {
			case first && strings.EqualFold(p.text, strings.TrimSpace(title)):
				t.Kind, t.By = TitleAgain, ByStraplineTitle
			case hasPay(fs):
				t.Facts = fs
				t.Kind, t.By = sections.Benefits, ByStraplinePay
			case p.mark == " + ":
				t.Kind, t.By = sections.Benefits, ByStraplinePerk
			case places.Line(p.text):
				t.Kind, t.By = sections.Details, ByPlace
			case len(strings.Fields(p.text)) <= straplineTermWords && straplineTerms.MatchString(p.text):
				t.Kind, t.By = sections.Details, ByStraplineTerms
			case first && titleInShort(p.text, title):
				// Only once it's no place or term: "Leeds" of "Warehouse
				// Operative Leeds" is the place (the wash-up of 2026-12-10).
				t.Kind, t.By = TitleAgain, ByStraplineTitle
			}
			out = append(out, t)
		}
	}
	return out
}

// titleInShort reports whether a strapline's first piece is the job's
// title, or the title in short, made only of its words: "Administrator"
// of "Administrator (Legal)".
func titleInShort(piece, title string) bool {
	if strings.EqualFold(piece, strings.TrimSpace(title)) {
		return true
	}
	pw, tw := chunk.ContentWords(piece), chunk.ContentWords(title)
	if len(pw) == 0 {
		return false
	}
	for w := range pw {
		if !tw[w] {
			return false
		}
	}
	return true
}
