// Package sections divides a job ad into sections, by the headings
// internal/headings found: its summary, responsibilities, requirements and
// the rest.
//
// Which section a heading starts is data, not code: headings.txt holds
// synonym rules, each a section and the phrases that mean it, which a
// grammar word list (github.com/nukopian/grammar) finds in the heading's
// key. Adding a synonym means adding it there.
package sections

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nukopian/grammar"
	"github.com/nukopian/jdc-lab/internal/headings"
)

// A Kind is a kind of section.
type Kind string

// The kinds of section. Summary is what comes before the first heading, the
// ad's opening, as well as what headings such as "Overview" and "The
// opportunity" start. Role is what the job is, under headings such as
// "About the role" and "Job description". Details holds the job's
// terms, such as its hours and contract, under headings like "Job details"
// or a field's label. Unmapped is what a heading of no known kind starts:
// its share of the text is how much is left to find phrases for.
const (
	Summary          Kind = "summary"
	Role             Kind = "role"
	Responsibilities Kind = "responsibilities"
	Requirements     Kind = "requirements"
	Desirable        Kind = "desirable"
	Benefits         Kind = "benefits"
	Company          Kind = "company"
	Apply            Kind = "apply"
	Legal            Kind = "legal"
	Details          Kind = "details"
	Unmapped         Kind = "unmapped"
)

// Kinds are all the kinds, in the order ads tend to have them.
var Kinds = []Kind{
	Summary, Role, Responsibilities, Requirements, Desirable, Benefits,
	Company, Apply, Legal, Details, Unmapped,
}

//go:embed headings.txt
var rules string

// phrases is the word list built from rules, finder the grammar that finds
// its phrases in a heading, and rank each kind's place among the rules,
// which decides between kinds when a heading has phrases of more than one.
var (
	phrases = grammar.NewWordList("sections",
		grammar.FoldCase(), grammar.LooseSpacing(), grammar.Plurals(), grammar.WholeWords(),
		grammar.MapOnly())
	finder *grammar.Grammar
	rank   = map[Kind]int{}
)

func init() {
	// MapOnly keeps the name of a kind written "phrases => kind" out of
	// its phrases.
	if err := phrases.AddRules(rules); err != nil {
		panic(fmt.Sprintf("sections: headings.txt: %v", err))
	}
	// Each rule's kind must be one of Kinds: a misspelt one would
	// otherwise be another kind of section, quietly. Its rank is where its
	// first rule comes.
	for i, k := range phrases.Canonicals() {
		if !slices.Contains(Kinds, Kind(k)) {
			panic(fmt.Sprintf("sections: headings.txt: %q is no kind of section", k))
		}
		rank[Kind(k)] = i
	}
	finder = grammar.MustCompile(`grammar Heading { token TOP { @sections } }`, phrases)

	for _, k := range Kinds {
		if _, ok := rank[k]; !ok && k != Unmapped {
			panic(fmt.Sprintf("sections: headings.txt has no rule for %q", k))
		}
	}
}

// Of returns the kind of section a heading starts, given its key (see
// headings.Key), and whether it's known. A heading starting "why" is
// benefits, whatever phrases are in it: it's a pitch to the reader ("Why
// Brightway?", "Why you'll love this role"). Otherwise, of the kinds its
// phrases point to, the one whose rule comes first in headings.txt wins,
// unless the heading is wholly of phrases of requirements and benefits
// joined by "&", "and" or a comma, when the first of them does:
// "Experience & Training" is requirements, as its author put experience
// first (see joined), where "training" alone is a benefit. Measured over
// every ad, the first phrase choosing whatever the kinds put "Pay &
// Benefits" in details, so it's only these two. With none, a heading starting "about" is company ("About Brightway
// Recruitment"), and a field's label details ("Working Hours").
func Of(key string) (Kind, bool) {
	first, _, _ := strings.Cut(key, " ")
	if first == "why" {
		return Benefits, true
	}
	if kinds := All(key); len(kinds) > 0 {
		if len(kinds) == 2 && slices.Contains(kinds, Requirements) && slices.Contains(kinds, Benefits) {
			if k, ok := joined(key); ok {
				return k, true
			}
		}
		return slices.MinFunc(kinds, byRank), true
	}
	if first == "about" {
		return Company, true
	}
	if headings.IsLabel(key) {
		return Details, true
	}
	return "", false
}

// byRank orders kinds by where their first rule comes in headings.txt.
func byRank(a, b Kind) int { return rank[a] - rank[b] }

// Explain says, in words, why Of gives a heading the kind it does, or
// why it gives none, following Of's order: for a phrase, the phrase as
// the heading has it, and any phrases of other kinds it outranked.
func Explain(key string) string {
	first, _, _ := strings.Cut(key, " ")
	if first == "why" {
		return `it starts "why"`
	}
	if kind, ok := Of(key); ok && len(All(key)) > 0 {
		matches := finder.FindAll(key, grammar.Outermost())
		made, _ := grammar.ToAll[Kind](matches)
		var won string
		var over []string
		for i, m := range matches.Items() {
			text := m.At("~").Str()
			switch {
			case made[i] == kind && won == "":
				won = text
			case made[i] != kind:
				over = append(over, fmt.Sprintf("%q (%s)", text, made[i]))
			}
		}
		if kind != slices.MinFunc(All(key), byRank) {
			return fmt.Sprintf("%q in headings.txt, the first of the phrases it joins, over %s", won, strings.Join(over, ", "))
		}
		if len(over) > 0 {
			return fmt.Sprintf("%q in headings.txt, over %s", won, strings.Join(over, ", "))
		}
		return fmt.Sprintf("%q in headings.txt", won)
	}
	switch {
	case first == "about":
		return `it starts "about"`
	case headings.IsLabel(key):
		return "a field's label"
	}
	return "no phrase in headings.txt"
}

// All returns every kind the phrases in a heading point to, in the order
// they come in it, each once: more than one means the heading's words
// disagree, and Of chose between them.
func All(key string) []Kind {
	// With Outermost, a phrase that starts inside another is found too, as
	// "you will need" is in "in this role you will need"; one wholly
	// inside a longer one is left out, as "profile" is in "company
	// profile", or it would outrank the phrase it's part of. A phrase
	// list's canonical values are always strings, so ToAll can't fail.
	made, _ := grammar.ToAll[Kind](finder.FindAll(key, grammar.Outermost()))
	var kinds []Kind
	for _, k := range made {
		if !slices.Contains(kinds, k) {
			kinds = append(kinds, k)
		}
	}
	return kinds
}

// Named returns the kind of section text names, if the whole of it is one
// of the phrases: "Responsibilities", but not "Our responsibilities to
// you". It's for text with no cue that it's a heading, such as a plain
// <p>Responsibilities</p>, where only an exact match is safe.
//
// An ampersand is read as "and", as the phrases spell it: "Skills &
// Experience" is "skills and experience" (record 2026-0121).
func Named(key string) (Kind, bool) {
	if ks := phrases.Canonical(key); len(ks) > 0 {
		return Kind(ks[0]), true
	}
	if and := strings.ReplaceAll(key, "&", "and"); and != key {
		if ks := phrases.Canonical(and); len(ks) > 0 {
			return Kind(ks[0]), true
		}
	}
	return "", false
}

// A Section is a heading and what follows it, up to the next heading that
// starts a section.
type Section struct {
	Kind Kind `json:"kind"`
	// Heading is the heading that started it, as written; empty for the
	// summary before the first heading.
	Heading string `json:"heading,omitempty"`
	// ByName is true when Heading had no cue to be a heading, and started
	// the section by being exactly a kind's phrase.
	ByName bool `json:"by_name,omitempty"`
	// Parts are what follows: text, list items and fields. A heading
	// followed at once by another has none.
	Parts []headings.Part `json:"parts,omitempty"`
}

// Divide divides an ad's parts into sections. Parts before the first
// heading are the summary. A heading of no known kind starts an Unmapped
// section, even a sub-heading such as "Software Development" among the
// requirements, so that what's left to map shows, unless only italic set
// it apart (see italicText); a line of text that is exactly a section's
// name, with no cue, starts that section, as does a short one with a
// kind's phrase in it before a list, or set off on its own in an ad
// whose markup marks no heading (see beforeList, headings.Part's Alone).
func Divide(parts []headings.Part) []Section {
	parts = Joined(parts)
	sections := []Section{{Kind: Summary}}
	for i, p := range parts {
		if Demoted(parts, i) {
			p.Role, p.Key, p.Italic = headings.Text, "", false
		}
		kind, ok := starts(p)
		if !ok && (p.Alone || i+1 < len(parts) && parts[i+1].Item) {
			kind, ok = beforeList(p)
		}
		if !ok && p.Plain {
			kind, ok = wholly(p.Text)
		}
		if ok {
			byName := p.Role != headings.Heading
			sections = append(sections, Section{Kind: kind, Heading: p.Text, ByName: byName})
			continue
		}
		last := &sections[len(sections)-1]
		last.Parts = append(last.Parts, p)
	}
	if len(sections[0].Parts) == 0 {
		sections = sections[1:]
	}
	return sections
}

// joiners are the words a heading of phrases joins them with: "Skills
// and Experience", "Your Skills", "The Role".
var joiners = map[string]bool{"and": true, "&": true, ",": true, "or": true, "of": true, "the": true, "your": true, "our": true}

// wholly reports whether text, a short line of plain text, is wholly of
// headings' phrases, its other words only joiners, and so a heading by
// its words however it stands: "Desirable Skills" or "Skills &
// Experience", but not "Excellent communication skills" (record
// 2026-0121). Of its phrases' kinds, Of chooses.
func wholly(text string) (Kind, bool) {
	key := headings.Key(text)
	if headings.KeyWords(key) > MaxListWords {
		return "", false
	}
	if _, _, ok := phrasesOf(key); !ok {
		return "", false
	}
	return Of(key)
}

// phrasesOf returns the kinds of the phrases a heading's key is wholly
// made of, in the order they come in it, and its other words, all
// joiners; ok is false if it has no phrase, or a word that's neither.
func phrasesOf(key string) (kinds []Kind, others []string, ok bool) {
	matches := finder.FindAll(key, grammar.Outermost())
	if len(matches.Items()) == 0 {
		return nil, nil, false
	}
	kinds, _ = grammar.ToAll[Kind](matches) // a phrase list's values are strings
	rest := " " + strings.NewReplacer("&", " & ", ",", " , ").Replace(key) + " "
	for _, m := range matches.Items() {
		rest = strings.Replace(rest, " "+m.At("~").Str()+" ", " ", 1)
	}
	others = strings.Fields(rest)
	for _, w := range others {
		if !joiners[w] {
			return nil, nil, false
		}
	}
	return kinds, others, true
}

// joined returns the kind of the first phrase of a heading wholly of
// phrases joined by "&", "and" or a comma, as "Experience & Training"
// and "Experience, Training & Qualifications" are: its author listed
// what it heads, most important first. Phrases side by side with no
// joiner, as "Desirable Skills", are one heading's words, not a list,
// and ok is false.
func joined(key string) (Kind, bool) {
	kinds, others, ok := phrasesOf(key)
	if !ok || len(kinds) < 2 {
		return "", false
	}
	for _, w := range others {
		if w == "&" || w == "and" || w == "," {
			return kinds[0], true
		}
	}
	return "", false
}

// MaxListWords is the most words a plain line before a list has to be
// taken as the list's heading: a sub-heading such as "Highly Desirable".
const MaxListWords = 6

// beforeList reports whether p, a plain line followed by a list, heads
// it: a short line, not a sentence, with a phrase of a kind of section,
// as "Essential Experience & Qualifications" is.
func beforeList(p headings.Part) (Kind, bool) {
	text := strings.TrimSpace(p.Text)
	if p.Role != headings.Text || p.Item || strings.HasSuffix(text, ".") {
		return "", false
	}
	key := headings.Key(text)
	if headings.KeyWords(key) > MaxListWords || len(All(key)) == 0 {
		return "", false
	}
	return Of(key)
}

// Joined returns parts with each title made longer joined back into one
// heading: "Head Chef Manager", not "Head Chef" and "Manager", a heading
// of no known kind after only a space (see headings.Part's Whole).
func Joined(parts []headings.Part) []headings.Part {
	var out []headings.Part
	for _, p := range parts {
		if _, known := Of(p.Key); p.Whole != "" && p.Role == headings.Heading && !known &&
			len(out) > 0 && out[len(out)-1].Role == headings.Repeat {
			out[len(out)-1] = headings.Part{Role: headings.Heading, Text: p.Whole, Key: headings.Key(p.Whole), Italic: p.Italic}
			continue
		}
		out = append(out, p)
	}
	return labelled(sentences(out))
}

// sentences returns parts with each line whose bold opening, of no known
// kind, runs on into its sentence, in lower case or after a comma or
// semicolon ("**Acme Staffing** are working with …"), made one line of
// text again, not a heading over the rest (roadmap 2026-0067). An opening
// of a known kind ("**Apply now** with your CV") starts its section still.
func sentences(parts []headings.Part) []headings.Part {
	var out []headings.Part
	for i := 0; i < len(parts); i++ {
		p := parts[i]
		if _, known := Of(p.Key); p.Role == headings.Heading && p.Lead && !known && i+1 < len(parts) {
			if rest := parts[i+1]; rest.Role == headings.Text && !rest.Item && runsOn(rest.Text) {
				out = append(out, headings.Part{Role: headings.Text, Text: joinLabel(p.Text, rest.Text), Added: p.Added})
				i++
				continue
			}
		}
		out = append(out, p)
	}
	return out
}

// runsOn reports whether the rest of a line after its bold opening goes on
// with the sentence: in lower case, or after a comma or semicolon.
func runsOn(rest string) bool {
	r, _ := utf8.DecodeRuneInString(rest)
	return unicode.IsLower(r) || r == ',' || r == ';'
}

// labelled returns parts with each run of lines that open with a bold
// label made the items of a list (roadmap 2026-0028): two or more lines,
// each a heading split off its bold opening (see headings.Part's Lead)
// and the text after it, with the same mark after each label, a colon, a
// dash or a bar, and most labels of no known kind; straight after a
// heading with nothing under it, not a code ("#LI-…") or a field in bold,
// or a line ending in a colon. A bold line of no known kind amid the run
// is one of its lines.
func labelled(parts []headings.Part) []headings.Part {
	var out []headings.Part
	for i := 0; i < len(parts); {
		n := labelRun(parts, i)
		if n == 0 || len(out) == 0 || !introduces(out[len(out)-1]) {
			out = append(out, parts[i])
			i++
			continue
		}
		for j := i; j < i+n; j++ {
			p := parts[j]
			item := headings.Part{Role: headings.Text, Text: p.Text, Item: true, Added: p.Added}
			if p.Lead {
				item.Text = joinLabel(p.Text, parts[j+1].Text)
				j++
			}
			out = append(out, item)
		}
		i += n
	}
	return out
}

// labelRun returns how many parts, from parts[i], make a run of lines that
// open with a bold label (see labelled), or 0.
func labelRun(parts []headings.Part, i int) int {
	pair := func(k int) bool {
		return k+1 < len(parts) && parts[k].Role == headings.Heading && parts[k].Lead &&
			parts[k+1].Role == headings.Text && !parts[k+1].Item
	}
	var marks []string
	unknown, end := 0, i
	for k := i; k < len(parts); {
		switch p := parts[k]; {
		case pair(k):
			marks = append(marks, labelMark(p.Text, parts[k+1].Text))
			if _, ok := Of(p.Key); !ok {
				unknown++
			}
			k += 2
			end = k
			continue
		case k > i && p.Role == headings.Heading && !p.Lead && !p.Italic && pair(k+1):
			if _, ok := Of(p.Key); !ok {
				k++
				continue
			}
		}
		break
	}
	if len(marks) < 2 || marks[0] == "" || 2*unknown <= len(marks) {
		return 0
	}
	for _, m := range marks {
		if m != marks[0] {
			return 0
		}
	}
	return end - i
}

// labelMark returns the mark after a bold label, ":", "-" or "|", or ""
// for none.
func labelMark(label, rest string) string {
	label = strings.TrimSpace(label)
	switch {
	case strings.HasSuffix(label, ":") || strings.HasPrefix(rest, ":"):
		return ":"
	case strings.HasSuffix(label, "-") || strings.HasPrefix(rest, "-"):
		return "-"
	case strings.HasPrefix(rest, "|"):
		return "|"
	}
	return ""
}

// introduces reports whether p can head a run of labelled lines: a
// heading, not one split off a line's bold opening, a code, or a label
// with its value ("Closing date: 14 October"); or a line of text ending
// in a colon.
func introduces(p headings.Part) bool {
	text := strings.TrimSpace(p.Text)
	switch {
	case p.Item:
		return false
	case p.Role == headings.Heading:
		label, value, _ := strings.Cut(text, ":")
		return !p.Lead && !strings.HasPrefix(text, "#") && (strings.TrimSpace(value) == "" || label == "")
	case p.Role == headings.Text:
		return strings.HasSuffix(text, ":")
	}
	return false
}

// joinLabel joins a bold label back to the rest of its line.
func joinLabel(label, rest string) string {
	if rest == "" || strings.ContainsRune(":,;.)", rune(rest[0])) {
		return label + rest
	}
	return label + " " + rest
}

// Subtitle reports whether parts[i] is the ad's subtitle: a heading of no
// known kind that the ad's title ran into, "Oldham" of "Head Chef -
// Oldham". It's no heading, but text, in the section it's in. A label
// after the title, ending in a colon ("You:") or over a list, is a
// heading still.
func Subtitle(parts []headings.Part, i int) bool {
	p := parts[i]
	if p.Role != headings.Heading || !p.AfterTitle || strings.HasSuffix(strings.TrimSpace(p.Text), ":") {
		return false
	}
	if i+1 < len(parts) && parts[i+1].Item {
		return false
	}
	_, ok := Of(p.Key)
	return !ok
}

// Demoted reports whether parts[i], a heading, is read as text: the ad's
// subtitle (see Subtitle), or a heading only italic set apart (see
// italicText).
func Demoted(parts []headings.Part, i int) bool {
	return Subtitle(parts, i) || italicText(parts, i)
}

// italicText reports whether parts[i] is a heading that only italic set
// apart, of no known kind and over no list: text, as italic sets notes,
// straplines and codes apart as often as headings.
func italicText(parts []headings.Part, i int) bool {
	p := parts[i]
	if p.Role != headings.Heading || !p.Italic {
		return false
	}
	if i+1 < len(parts) && parts[i+1].Item {
		return false
	}
	_, ok := Of(p.Key)
	return !ok
}

// starts reports whether p starts a section, and of what kind.
func starts(p headings.Part) (Kind, bool) {
	switch {
	case p.Role == headings.Heading:
		if kind, ok := Of(p.Key); ok {
			return kind, true
		}
		return Unmapped, true
	case p.Role == headings.Text && !p.Item:
		return Named(headings.Key(p.Text))
	}
	return "", false
}
