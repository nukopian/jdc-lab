// Package clean normalises an ad's text for the stages that read it, and
// for search: structure in English words, not symbols.
//
// Emoji, pictographs and the symbols ads use as bullets go, as do
// invisible and control characters and the replacement character left by
// text mis-encoded; odd spaces become plain ones, and typographic quotes,
// dashes and ellipses plain ASCII. Letters, figures and currency signs
// stay, accented letters included: "Café" and "£30,000" are words. A
// symbol that opens a line and stands for one thing becomes the English
// label it stands for, so "📍 Leeds" is "Location: Leeds", a field.
package clean

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// labels are the symbols that, opening a line, stand for one thing, and
// the English label each becomes: those ads use most, with one meaning.
// The telephone receiver is no label: "📞 Participate in an on-call rota"
// is no contact, so it goes, and the sieve reads the text (roadmap
// 2026-0027, D3).
var labels = map[rune]string{
	0x1F4CD: "Location", // round pushpin
	0x1F4B7: "Pay",      // banknote with pound sign
	0x1F4B0: "Pay",      // money bag
	0x23F0:  "Hours",    // alarm clock
	0x23F1:  "Hours",    // stopwatch
	0x1F4E7: "Email",    // e-mail symbol
}

func init() {
	// Every clock face, one o'clock to twelve-thirty, is Hours (D2).
	for r := rune(0x1F550); r <= 0x1F567; r++ {
		labels[r] = "Hours"
	}
}

// Strapline reports whether s is a line of pieces between bars with a
// label symbol among them, "📍 Scunthorpe | 💰 Up to £24 per hour | 🕐
// Monday to Friday": it takes no label, its symbols go, and the sieve
// splits it as a strapline (roadmap 2026-0027, D1).
func Strapline(s string) bool {
	return hasLabel(s) && strings.Contains(Text(s), " | ")
}

// hasLabel reports whether s has a label symbol: "📍", "💰".
func hasLabel(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { _, ok := labels[r]; return ok })
}

// fold are the punctuation marks that become plain ASCII: quotes and
// primes, hyphens and dashes, and the ellipsis. An em dash, a break in a
// sentence, becomes " -- ", an en dash or hyphen "-". Full-width forms
// become what they're the width of (see Text).
var fold = map[rune]string{
	0x2018: "'", 0x2019: "'", 0x201A: "'", 0x201B: "'", 0x2032: "'", 0x2039: "'", 0x203A: "'",
	0x201C: `"`, 0x201D: `"`, 0x201E: `"`, 0x201F: `"`, 0x2033: `"`, 0x00AB: `"`, 0x00BB: `"`,
	0x2010: "-", 0x2011: "-", 0x2012: "-", 0x2013: "-", 0x2212: "-", 0xFE63: "-",
	0x2014: " -- ", 0x2015: " -- ",
	0x2026: "...",
	0x00B4: "'", '`': "'", // an acute accent and a backtick, used as apostrophes
}

// gone reports whether r goes: a symbol other than a currency sign or
// the degree sign, a bullet, or a character no one sees.
func gone(r rune) bool {
	switch {
	case r == 0x00B0: // the degree sign: "30°C"
		return false
	case unicode.Is(unicode.So, r), unicode.Is(unicode.Sk, r), unicode.Is(unicode.Co, r), unicode.Is(unicode.Cf, r):
		return true // emoji, pictographs, modifiers, private use (Word's bullet), zero-width
	case unicode.IsControl(r) && r != '\n' && r != '\t':
		return true
	case variation(r):
		return true
	case r == 0xFFFD: // the replacement character, from mis-encoded text
		return true
	}
	switch r {
	case 0x2022, 0x2023, 0x2043, 0x00B7, 0x2219, 0x25CF, 0x25CB, 0x25AA, 0x25AB, 0x25A0, 0x25A1,
		0x25C6, 0x25C7, 0x2756, 0x27A2, 0x27A4, 0x2794: // bullets that aren't symbols by category
		return true
	}
	return false
}

// Text returns s normalised: see the package's doc. Spaces are collapsed,
// and trimmed from both ends.
func Text(s string) string {
	if !fastText {
		return slowText(s)
	}
	var b spaced
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if c := s[i]; c < utf8.RuneSelf {
			i++
			switch k := asciiText[c]; k {
			case 0:
			case ' ':
				b.gap = true
			default:
				b.byte(k)
			}
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		i += n
		f, folds := fold[r] // before gone, as some it folds are symbols
		switch {
		case folds:
			b.string(f)
		case gone(r):
		case unicode.IsSpace(r):
			b.gap = true
		case r >= 0xFF01 && r <= 0xFF5E: // full-width forms of ASCII
			b.byte(byte(r - 0xFEE0))
		default:
			b.rune(r)
		}
	}
	return b.String()
}

// fastText turns on Text's fast path, which reads ASCII from asciiText
// and collapses spaces as it goes, rather than splitting the text into
// words and joining them. TestFastTextChangesNothing compares the two.
var fastText = true

// asciiText is what Text writes for each ASCII character: itself, its
// fold, a space, or nothing (0). It's worked out from slowText, so the
// two can't disagree.
var asciiText = func() (t [utf8.RuneSelf]byte) {
	for c := range t {
		switch k := slowText("x" + string(rune(c)) + "x"); k {
		case "xx":
			t[c] = 0
		case "x x":
			t[c] = ' '
		default:
			t[c] = k[1]
		}
	}
	return t
}()

// spaced builds text with its spaces collapsed and trimmed: a space owed
// is written only before the next character, so none ends the text.
type spaced struct {
	strings.Builder
	gap bool // a space is owed
}

func (b *spaced) byte(c byte) {
	if b.gap && b.Len() > 0 {
		b.WriteByte(' ')
	}
	b.gap = false
	b.WriteByte(c)
}

func (b *spaced) rune(r rune) {
	if b.gap && b.Len() > 0 {
		b.WriteByte(' ')
	}
	b.gap = false
	b.WriteRune(r)
}

// string writes s, an ASCII fold, its spaces owed as others are.
func (b *spaced) string(s string) {
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			b.gap = true
		} else {
			b.byte(s[i])
		}
	}
}

// slowText is Text without its fast path.
func slowText(s string) string {
	var b strings.Builder
	for _, r := range s {
		f, folds := fold[r] // before gone, as some it folds are symbols
		switch {
		case folds:
			b.WriteString(f)
		case gone(r):
			continue
		case unicode.IsSpace(r):
			b.WriteByte(' ')
		case r >= 0xFF01 && r <= 0xFF5E: // full-width forms of ASCII
			b.WriteRune(r - 0xFEE0)
		default:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// Line returns a line of text normalised, as Text does, with a label
// symbol that opens it written as its English label, unless the line has
// a label of its own, or ends as a heading does, with ":", "?" or "!":
// "📍 Leeds" is "Location: Leeds", but "📍 Location: Leeds" and "💰 Why
// apply?" stay as they are. added is what was added, for comparing the
// line with what the ad had. A line in bold, a heading's, takes Text.
func Line(s string) (text, added string) {
	// "*Servicing…" and "- Full-time…" lose their bullet; "1. Full-time…"
	// keeps its number, which is the ad's text.
	if mark, rest := asciiBullet(s); symbolMark(mark) {
		s = rest
		if t := strings.TrimSpace(s); strings.HasSuffix(t, mark) {
			s = strings.TrimSuffix(t, mark) // "* Hiring now *" is decoration
		}
	}
	text = Text(s)
	if hasLabel(s) && strings.Contains(text, " | ") { // Strapline, cleaned once
		return text, ""
	}
	label := opening(s)
	if label == "" || text == "" || labelled(text) || strings.ContainsAny(text[len(text)-1:], ":?!") || !fits(label, text) {
		return text, ""
	}
	added = label + ": "
	return added + text, added
}

// Lead returns a line's bold lead, cleaned as Text cleans it, and the
// line, as Line cleaned it, made to agree: if the line lost a bullet the
// lead opened with, the lead loses it too ("*Please note" of "*Please
// note:- …"), and if the lead closes with the same mark, the marks are
// emphasis, and the closing one goes from both ("*Recommend a friend* -
// …" is "Recommend a friend - …").
func Lead(lead, line string) (string, string) {
	l := Text(lead)
	if strings.HasPrefix(line, l) {
		return l, line
	}
	mark, rest := asciiBullet(lead)
	if !symbolMark(mark) {
		return l, line
	}
	l = Text(rest)
	if inner := strings.TrimSpace(strings.TrimSuffix(l, mark)); symbolMark(mark) && inner != l && strings.HasPrefix(line, l) {
		return inner, inner + line[len(l):]
	}
	return l, line
}

// values say what a label's value has in it, so that a heading after a
// symbol, such as "💷 What We Offer", isn't taken for one. A location
// can be any words.
var values = map[string][]string{
	"Pay":     {"£", "$", "€", "competitive", "negotiable", "doe", "per hour", "per annum", "ph", "k"},
	"Hours":   {"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday", "mon", "fri", "full time", "full-time", "part time", "part-time", "flexible", "shift", "days", "nights", "hours", "am", "pm"},
	"Contact": {"call", "phone", "removed", "text", "whatsapp"},
	"Email":   {"@", "removed", "email", "e-mail"},
}

// fits reports whether text could be a value of label: a location can be
// anything, and the others need a figure or one of their values' words.
// Pay's figure must open the text, as "What we offer in 2025" isn't pay.
func fits(label, text string) bool {
	switch first, _ := utf8.DecodeRuneInString(text); {
	case label == "Location":
		return true
	case label == "Pay" && unicode.IsDigit(first):
		return true
	case label != "Pay" && strings.ContainsFunc(text, unicode.IsDigit):
		return true
	}
	lower := strings.ToLower(text)
	for _, v := range values[label] {
		if strings.ContainsAny(v, "£$€@") && strings.Contains(lower, v) || word(lower, v) {
			return true
		}
	}
	return false
}

// word reports whether w is in s as a word, with no letter either side.
func word(s, w string) bool {
	for i := 0; ; {
		j := strings.Index(s[i:], w)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(w)
		before, _ := utf8.DecodeLastRuneInString(s[:start])
		after, _ := utf8.DecodeRuneInString(s[end:])
		if !unicode.IsLetter(before) && !unicode.IsLetter(after) {
			return true
		}
		i = start + 1
	}
}

// opening returns the English label of the label symbol that opens s,
// past any spaces and other symbols before it, or "".
func opening(s string) string {
	for _, r := range s {
		if l, ok := labels[r]; ok {
			return l
		}
		if !gone(r) && !unicode.IsSpace(r) {
			return ""
		}
	}
	return ""
}

// Bullet returns the symbol a line opens with, past any spaces and
// invisible characters, when it
// stands as a bullet: an emoji or bullet symbol, with text after it, and
// not the symbol the line ends with, as "📢 Hiring now 📢" is decoration.
// Lines in a row that open with the same bullet are a list. It's "" for
// a line that opens with none.
func Bullet(s string) string {
	if mark, rest := asciiBullet(s); mark != "" {
		if Text(rest) == "" || symbolMark(mark) && strings.HasSuffix(strings.TrimSpace(rest), mark) {
			return ""
		}
		return mark
	}
	s = strings.TrimLeftFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) })
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 || !gone(r) || variation(r) {
		return ""
	}
	if Text(s[size:]) == "" {
		return ""
	}
	end := strings.TrimRightFunc(s, func(r rune) bool { return unicode.IsSpace(r) || variation(r) })
	if last, _ := utf8.DecodeLastRuneInString(end); last == r {
		return ""
	}
	return string(r)
}

// asciiBullet returns the plain-text bullet a line opens with, past any
// spaces and invisible characters, and the line after it: "*", or "-"
// before a space or a letter, so "-5 degrees" keeps its minus; "+", ">"
// or a dash, "–" or "—", before a space; or an item's number or letter
// (see numbered). It's "" for a line that opens with none.
func asciiBullet(s string) (mark, rest string) {
	s = strings.TrimLeftFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) })
	switch {
	case strings.HasPrefix(s, "*") && !strings.HasPrefix(s, "**"):
		return "*", s[1:]
	case strings.HasPrefix(s, "-"):
		next, _ := utf8.DecodeRuneInString(s[1:])
		if next == ' ' || unicode.IsLetter(next) {
			return "-", s[1:]
		}
	}
	for _, m := range []string{"+", ">", "–", "—"} {
		if strings.HasPrefix(s, m+" ") {
			return m, s[len(m):]
		}
	}
	return numbered(s)
}

// Numbered reports whether a line opens with an item's number or letter,
// as "1. Survey sites" and "(b) Write reports" do (see numbered): a
// list's item that carries its own mark (record 2026-0121).
func Numbered(s string) bool {
	mark, _ := asciiBullet(s)
	return mark != "" && !symbolMark(mark)
}

// symbolMark reports whether a bullet is a symbol, which goes from its
// line and may close it as decoration ("* Hiring now *"), rather than an
// item's number or letter, which stays.
func symbolMark(mark string) bool {
	return mark != "" && !strings.ContainsAny(mark, ".)")
}

// numbered returns the number or letter a line of plain text opens with
// as a list's item, written as its kind, and the line after it: "1." of
// "12. …", "1)" of "3) …", "(1)" of "(3) …", "a)" of "b) …" or "iv) …",
// "(a)" of "(c) …", and "a." of "c. …" (record 2026-0121). A space must
// follow, so "1.5 days" is no item; a number has at most two figures,
// so "2026." is a year; and a capital before a full stop is an initial,
// as in "A. N. Other".
func numbered(s string) (mark, rest string) {
	open := strings.HasPrefix(s, "(")
	body := strings.TrimPrefix(s, "(")
	n := 0
	for n < len(body) && body[n] >= '0' && body[n] <= '9' {
		n++
	}
	kind := "1"
	if n == 0 {
		for n < len(body) && n < 4 && strings.ContainsRune("ivx", rune(body[n])) {
			n++
		}
		if n < 2 { // not a numeral of two letters or more: one letter
			n = 0
			if len(body) > 0 && (body[0] >= 'a' && body[0] <= 'z' || body[0] >= 'A' && body[0] <= 'Z') {
				n = 1
			}
		}
		kind = "a"
	}
	if n == 0 || n > 2 && kind == "1" || n+1 >= len(body) || body[n+1] != ' ' {
		return "", s
	}
	end := body[n]
	switch {
	case open && end == ')':
		return "(" + kind + ")", body[n+1:]
	case open:
		return "", s
	case end == ')':
		return kind + ")", body[n+1:]
	case end == '.' && (kind == "1" || body[0] >= 'a' && body[0] <= 'z'):
		return kind + ".", body[n+1:]
	}
	return "", s
}

// variation reports whether r is a variation selector, or the keycap
// that follows a figure: marks on the symbol before them.
func variation(r rune) bool {
	return r >= 0xFE00 && r <= 0xFE0F || r == 0x20E3
}

// labelled reports whether text starts with a label of its own: a few
// words, then a colon, or a dash between spaces.
func labelled(text string) bool {
	i := strings.IndexAny(text, ":")
	if j := strings.Index(text, " - "); j >= 0 && (i < 0 || j < i) {
		i = j
	}
	return i > 0 && len(strings.Fields(text[:i])) <= 4
}

// jobCode matches a job board's code on a line of its own: a hashtag
// ("#LI-KC1", "#BB1", "#2003"), or a line opening with one that opens
// with a letter, whatever follows ("#LI-Hybrid #LI-DNI", at the
// maintainer's word), or an "IND…" code ("INDPSAL", "IND-TEACH")
// (roadmap 2026-0042, D2); not capitals and figures alone, as "HS2" is a
// railway and "M25" a road, nor a number that opens prose ("#1 rated
// estate agent", the wash-up of 2026-12-10); and four figures or more
// alone, without the hashtag ("0854"), as the maintainer found closing
// the benefits, but not fewer, a field's value ("Salary Scale Point: 15").
var jobCode = regexp.MustCompile(`^(?:#[A-Za-z][\w-]*(?:\s.*)?|#?[0-9]{4,}|#[0-9][\w-]*|IND-?[A-Z]{2,})$`)

// notJobCodes are English words an "IND…" code's shape would take.
var notJobCodes = map[string]bool{
	"industry": true, "industries": true, "industrial": true, "india": true, "indian": true, "index": true,
	"indoor": true, "indoors": true, "indeed": true, "indigo": true, "independent": true, "individual": true,
	"individuals": true, "induction": true, "indirect": true,
}

// JobCode reports whether s is only a job board's code, one token, not a
// word: "INDPSAL", "#LI-KC1", but not "HS2" or "INDUSTRY".
func JobCode(s string) bool {
	s = strings.TrimSpace(s)
	return jobCode.MatchString(s) && !notJobCodes[strings.ToLower(s)]
}
