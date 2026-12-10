// Package wordpiece tokenizes text as BERT's uncased tokenizer does, the one
// the lab's classifiers, bge-small and MiniLM-L6, read with (roadmap 2026-0036).
//
// It does what Hugging Face's tokenizers library does for a BERT model, step
// by step, and is held to it token for token by the tests, against
// encodings Python wrote (testdata/encoded.jsonl):
//
//  1. The special tokens, such as [SEP], are taken out of the raw text
//     first, exactly as written, and kept whole.
//  2. Normalize: control characters are dropped and whitespace made a
//     space; Chinese characters are spaced apart; accents are stripped
//     (Unicode NFD, nonspacing marks dropped); and it's lower-cased.
//  3. Split: on whitespace, which goes, and on punctuation, each mark a
//     word of its own.
//  4. WordPiece: each word is the longest piece of the vocabulary from its
//     start, then the longest from where that ends, written with "##"
//     before it, and so on; a word with no such pieces, or longer than 100
//     characters, is [UNK].
//
// Pair makes the classifier's input from a heading and a line, and Batch
// pads a batch of them for ONNX Runtime.
package wordpiece

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// MaxLen is how many tokens the classifier reads of a pair, at most,
// [CLS] and the two [SEP]s included (train_classifier.py's max_length).
const MaxLen = 128

// maxWord is the most characters a word may have before it's [UNK].
const maxWord = 100

// The special tokens, as the vocabulary writes them.
const (
	Pad  = "[PAD]"
	Unk  = "[UNK]"
	Cls  = "[CLS]"
	Sep  = "[SEP]"
	Mask = "[MASK]"
)

var specials = []string{Pad, Unk, Cls, Sep, Mask}

// A Tokenizer holds a vocabulary: each piece, and its id.
type Tokenizer struct {
	ids                map[string]int64
	unk, cls, sep, pad int64
	longest            int // the longest piece, in bytes
}

// Load reads a vocabulary from path, a piece a line, the first line's
// piece having id 0, as BERT's vocab.txt does.
func Load(path string) (*Tokenizer, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var pieces []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		pieces = append(pieces, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	t, err := New(pieces)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

// New makes a tokenizer from a vocabulary, each piece's id its place in
// pieces. It must hold the special tokens.
func New(pieces []string) (*Tokenizer, error) {
	t := &Tokenizer{ids: make(map[string]int64, len(pieces))}
	for i, p := range pieces {
		if _, dup := t.ids[p]; dup {
			return nil, fmt.Errorf("the piece %q is there twice", p)
		}
		t.ids[p] = int64(i)
		t.longest = max(t.longest, len(p))
	}
	for _, s := range specials {
		if _, ok := t.ids[s]; !ok {
			return nil, fmt.Errorf("no %s in the vocabulary", s)
		}
	}
	t.unk, t.cls, t.sep, t.pad = t.ids[Unk], t.ids[Cls], t.ids[Sep], t.ids[Pad]
	return t, nil
}

// Size is how many pieces the vocabulary has.
func (t *Tokenizer) Size() int { return len(t.ids) }

// IDs returns the ids of text's tokens, with no special tokens added.
func (t *Tokenizer) IDs(text string) []int64 {
	var ids []int64
	t.each(text, func(piece string, id int64) { ids = append(ids, id) })
	return ids
}

// Tokens returns text's tokens, as the vocabulary writes them.
func (t *Tokenizer) Tokens(text string) []string {
	var ps []string
	t.each(text, func(piece string, id int64) { ps = append(ps, piece) })
	return ps
}

// each calls f with each of text's tokens and its id, in order.
func (t *Tokenizer) each(text string, f func(piece string, id int64)) {
	for text != "" {
		// Step 1: up to the next special token, if any.
		at, special := len(text), ""
		for _, s := range specials {
			if i := strings.Index(text, s); i >= 0 && i < at {
				at, special = i, s
			}
		}
		for _, w := range Split(Normalize(text[:at])) {
			t.word(w, f)
		}
		if special == "" {
			return
		}
		f(special, t.ids[special])
		text = text[at+len(special):]
	}
}

// word calls f with each piece of w (step 4), or with [UNK] alone.
func (t *Tokenizer) word(w string, f func(piece string, id int64)) {
	if utf8.RuneCountInString(w) > maxWord {
		f(Unk, t.unk)
		return
	}
	type found struct {
		piece string
		id    int64
	}
	var pieces []found
	for start := 0; start < len(w); {
		prefix := ""
		if start > 0 {
			prefix = "##"
		}
		// The longest piece from start: try each end from the furthest a
		// piece could reach back, ending only on a character's boundary.
		end := min(len(w), start+t.longest)
		for ; end > start; end-- {
			if end < len(w) && !utf8.RuneStart(w[end]) {
				continue
			}
			if id, ok := t.ids[prefix+w[start:end]]; ok {
				pieces = append(pieces, found{prefix + w[start:end], id})
				break
			}
		}
		if end == start {
			f(Unk, t.unk)
			return
		}
		start = end
	}
	for _, p := range pieces {
		f(p.piece, p.id)
	}
}

// Normalize does step 2 to s: control characters dropped, whitespace
// made a space, Chinese characters spaced apart, accents stripped, and
// lower case.
func Normalize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == 0 || r == utf8.RuneError || isControl(r):
		case isSpace(r):
			b.WriteByte(' ')
		case isChinese(r):
			b.WriteByte(' ')
			b.WriteRune(r)
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	d := norm.NFD.String(b.String())
	b.Reset()
	for _, r := range d {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// Split does step 3 to normalized text: words, split on whitespace and
// around each punctuation mark.
func Split(s string) []string {
	var words []string
	start := -1 // where the word being read began, or -1
	for i, r := range s {
		switch {
		case unicode.IsSpace(r):
			if start >= 0 {
				words = append(words, s[start:i])
				start = -1
			}
		case isPunct(r):
			if start >= 0 {
				words = append(words, s[start:i])
				start = -1
			}
			words = append(words, s[i:i+utf8.RuneLen(r)])
		default:
			if start < 0 {
				start = i
			}
		}
	}
	if start >= 0 {
		words = append(words, s[start:])
	}
	return words
}

// isControl reports whether r is dropped as a control character: any in
// Unicode's categories Cc, Cf, Co and Cs, except tab, newline and carriage
// return, which are whitespace. Unassigned characters (Cn) are kept, as
// the Rust library keeps them.
func isControl(r rune) bool {
	if r == '\t' || r == '\n' || r == '\r' {
		return false
	}
	return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Co, unicode.Cs)
}

// isSpace reports whether r is whitespace: Unicode's White_Space property,
// which Go's unicode.IsSpace and Rust's char::is_whitespace both follow.
// Whitespace that is also a control character (such as vertical tab) is
// dropped before this is asked.
func isSpace(r rune) bool { return unicode.IsSpace(r) }

// isPunct reports whether r is punctuation to BERT: any ASCII character
// that isn't a letter, digit, space or control character, such as $ and
// +, or any in Unicode's punctuation categories.
func isPunct(r rune) bool {
	if r < utf8.RuneSelf {
		return r > ' ' && r < 0x7f && !('0' <= r && r <= '9' || 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z')
	}
	return unicode.IsPunct(r)
}

// isChinese reports whether r is in one of the CJK blocks BERT spaces
// apart, so that each character is a word.
func isChinese(r rune) bool {
	return 0x4E00 <= r && r <= 0x9FFF ||
		0x3400 <= r && r <= 0x4DBF ||
		0x20000 <= r && r <= 0x2A6DF ||
		0x2A700 <= r && r <= 0x2B73F ||
		0x2B740 <= r && r <= 0x2B81F ||
		0x2B920 <= r && r <= 0x2CEAF ||
		0xF900 <= r && r <= 0xFAFF ||
		0x2F800 <= r && r <= 0x2FA1F
}

// An Encoding is a pair as the classifier reads it: its token ids, each
// token's type (0 for the heading's, 1 for the line's) and the attention
// mask (1 for a token, 0 for padding).
type Encoding struct {
	IDs, Types, Mask []int64
}

// Pair encodes a heading and a line as the classifier reads them,
// [CLS] heading [SEP] line [SEP], cut to MaxLen tokens as Hugging Face's
// "longest first" cuts them (see cut).
func (t *Tokenizer) Pair(heading, line string) Encoding {
	a, b := t.IDs(heading), t.IDs(line)
	na, nb := cut(len(a), len(b), MaxLen-3)
	a, b = a[:na], b[:nb]
	n := len(a) + len(b) + 3
	e := Encoding{
		IDs:   make([]int64, 0, n),
		Types: make([]int64, n),
		Mask:  make([]int64, n),
	}
	e.IDs = append(e.IDs, t.cls)
	e.IDs = append(e.IDs, a...)
	e.IDs = append(e.IDs, t.sep)
	e.IDs = append(e.IDs, b...)
	e.IDs = append(e.IDs, t.sep)
	for i := range e.Mask {
		e.Mask[i] = 1
		if i >= len(a)+2 {
			e.Types[i] = 1
		}
	}
	return e
}

// cut returns how many of a pair's na and nb tokens to keep so that there
// are at most limit, as the Rust library's "longest first" does: if the
// shorter fits in half, the longer has the rest; if not, each has half,
// the longer (the second, if they're as long) the odd one over.
func cut(na, nb, limit int) (int, int) {
	if na+nb <= limit {
		return na, nb
	}
	short, long, swap := na, nb, false
	if na > nb {
		short, long, swap = nb, na, true
	}
	if short > limit {
		long = short
	} else {
		long = max(short, limit-short)
	}
	if short+long > limit {
		short = limit / 2
		long = short + limit%2
	}
	if swap {
		return long, short
	}
	return short, long
}

// Batch pads es to the longest of them, as Python pads a batch, and lays
// them out row by row for ONNX Runtime: ids, types and mask, each
// len(es)×length.
func (t *Tokenizer) Batch(es []Encoding) (ids, types, mask []int64, length int) {
	for _, e := range es {
		length = max(length, len(e.IDs))
	}
	n := len(es) * length
	ids, types, mask = make([]int64, n), make([]int64, n), make([]int64, n)
	for i, e := range es {
		row := i * length
		copy(ids[row:], e.IDs)
		for j := len(e.IDs); j < length; j++ {
			ids[row+j] = t.pad
		}
		copy(types[row:], e.Types)
		copy(mask[row:], e.Mask)
	}
	return ids, types, mask, length
}
