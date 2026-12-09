package sieve

import (
	"regexp"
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
// a cleaned en or em dash between words is " -- ".
var straplineMarks = []string{" | ", " + ", " -- ", " - "}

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
func strapline(text, title string, afterTitle bool) []piece {
	title = strings.TrimSpace(title)
	fs := facts.Find(text)
	if !hasPay(fs) || strings.Contains(text, ". ") || strings.HasSuffix(strings.TrimSpace(text), ".") {
		return nil // no pay, or prose that opens with the title
	}
	if afterTitle {
		title = ""
	} else if title == "" || len(text) <= len(title) || !strings.EqualFold(text[:len(title)], title) {
		return nil
	} else if next, _ := utf8.DecodeRuneInString(text[len(title):]); unicode.IsLetter(next) || unicode.IsDigit(next) {
		return nil // the title made longer: "Sales Engineers"
	} else if strings.HasPrefix(strings.TrimSpace(text[len(title):]), "/") {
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
	for _, m := range straplineMarks {
		if strings.HasPrefix(rest, m) {
			rest, mark = rest[len(m):], m
			break
		}
	}
	at := utf8.RuneCountInString(text) - utf8.RuneCountInString(rest) // rest's first rune, in text
	start := 0
	for i := 0; i < len(rest); {
		m := markAt(rest[i:])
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
		p.text = strings.TrimSpace(strings.Trim(p.text, "|-+"))
		if p.text != "" {
			out = append(out, p)
		}
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// markAt returns the strapline mark s opens with, or "".
func markAt(s string) string {
	for _, m := range straplineMarks {
		if strings.HasPrefix(s, m) {
			return m
		}
	}
	return ""
}

// splitStraplines replaces each strapline among an ad's first lines with
// its pieces, each a line of its own, and places those D2 settles: the
// title is the title again, left out; a piece with pay, or a perk joined
// to it by "+", the benefits; a place the details. The rest are left to
// the steps that follow, which place the job's terms in the details and
// the rest of the ad's opening in the summary.
func splitStraplines(ls []Line, title string) []Line {
	var out []Line
	for _, l := range ls {
		ps := []piece(nil)
		if l.part < straplineLines && !l.item && l.Section == sections.Summary {
			ps = strapline(l.Text, title, l.afterTitle)
		}
		if ps == nil {
			out = append(out, l)
			continue
		}
		for k, p := range ps {
			t := l
			t.Text, t.Sentence, t.Kind, t.By, t.piece = p.text, k+1, Uncategorised, "", true
			switch fs := facts.Find(p.text); {
			case k == 0 && !l.afterTitle:
				t.Kind, t.By = TitleAgain, ByStraplineTitle
			case hasPay(fs):
				t.Facts = fs
				t.Kind, t.By = sections.Benefits, ByStraplinePay
			case p.mark == " + ":
				t.Kind, t.By = sections.Benefits, ByStraplinePerk
			case chunk.PlacesLine(p.text):
				t.Kind, t.By = sections.Details, ByPlace
			case len(strings.Fields(p.text)) <= straplineTermWords && straplineTerms.MatchString(p.text):
				t.Kind, t.By = sections.Details, ByStraplineTerms
			}
			out = append(out, t)
		}
	}
	return out
}
