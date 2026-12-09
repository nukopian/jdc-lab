// Package chunk turns an ad's sections into chunks, as an embedding job
// would ask for them: each with its kind and heading, its text, what to
// do with it (embed it, keep it as metadata, or leave it out), about how
// many tokens it is, and what placed it in its section.
//
// The sections that say what the job is are embedded: the summary, the
// role, responsibilities, requirements and desirable; and the company's,
// the employer's own words, with the summary, where its standard text is
// found as boilerplate. Details are metadata; benefits, apply and legal are
// left out. An unmapped section,
// whose heading has no known kind, is placed by a guess (see guess): by
// its lines' wording, or as the summary; or, when it's boilerplate, the
// advertiser's or after the apply text, its text goes to the boilerplate
// chunk, under its heading, and its fields to a details chunk.
//
// Fields, and facts in prose, stay in their sections' chunks, but the details
// list them too, as metadata, without their text: every field, and every fact
// read in a section's lines, but those about the employer or applying.
//
// Text found as boilerplate leaves the embedded chunks for
// one chunk of its own, at the end, left out but there to see, each line
// with the section it came from: the verdict catches advertisers'
// footers, but also job lines common to many ads ("high levels of
// accuracy and attention to detail"), and this is where they show. Other
// chunks keep theirs, as part of what they say: an advertiser's
// standard perks are still a list of benefits.
//
// An ad's chunks of each kind are one chunk, the desirable joining the
// requirements, each section's heading a line over its own lines (see
// together).
//
// The chunks come with what says what the job is first: the title (see
// AdOf), the summary, the role, responsibilities and requirements, in that
// order; then the rest
// in the ad's order, the chunks of lines placed by their wording and of
// lines of facts after its own; and the boilerplate last.
package chunk

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"

	bp "github.com/nukopian/jdc-lab/internal/boilerplate"
	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/wording"
)

// Boilerplate is the kind of the chunk of an ad's boilerplate.
const Boilerplate sections.Kind = "boilerplate"

// Title is the kind of the chunk of an ad's title: its title field.
const Title sections.Kind = "title"

// What to do with a chunk.
const (
	Embed    = "embed"
	Metadata = "metadata"
	LeaveOut = "leave out"
)

// A Field is a label and its value: "salary", "£30,000".
type Field struct {
	Label string `json:"label" yaml:"label"`
	Value string `json:"value" yaml:"value"`
}

// A Chunk is one section of an ad, ready for what's done with it.
type Chunk struct {
	Kind    sections.Kind `json:"kind" yaml:"kind"`
	Heading string        `json:"heading,omitempty" yaml:"heading,omitempty"`
	// PlacedBy says what gave the chunk its kind.
	PlacedBy string `json:"placed_by" yaml:"placed_by"`
	// Use is Embed, Metadata or LeaveOut.
	Use string `json:"use" yaml:"use"`
	// Text is the chunk's heading and text, a line each, a list's items
	// as "- " entries.
	Text   string  `json:"text" yaml:"text"`
	Fields []Field `json:"fields,omitempty" yaml:"fields,omitempty"`
	// Facts are the facts a details chunk lists (see internal/facts): pay,
	// with its basis, hours, work pattern, remote or hybrid, schedule,
	// location, and the checks the job requires.
	Facts []facts.Fact `json:"facts,omitempty" yaml:"facts,omitempty"`
	// Unmapped is how many of the boilerplate chunk's tokens are text of
	// unmapped sections: what's left to map.
	Unmapped int `json:"unmapped_tokens,omitempty" yaml:"unmapped_tokens,omitempty"`
	// Tokens is about how many tokens Text is: four for every three
	// words, as models' tokenizers make of English.
	Tokens int `json:"tokens" yaml:"tokens"`
}

// AdOf returns an ad's chunks, with its totals: its title, the ad's title
// field, as a chunk of its own, first and embedded, as titles embed well
// alone; then its sections' chunks (see Of). The title is counted in the
// ad's tokens. A title the ad writes as a field ("Job Title: …") leaves
// the embedded chunks, so as not to be embedded twice, and is listed in
// the details, as fields are; and so does a title the ad writes again as
// the first line it embeds (see withoutTitle).
func AdOf(id, title string, ss []sections.Section, boilerplate func(string) bool) Ad {
	return Titled(id, title, ss, withoutRepeats(withoutTitle(of(ss, boilerplate, title), title), title))
}

// Titled returns an ad whose sections ss were placed in chunks cs, with
// its title, the ad's title field, as a chunk of its own, first and
// embedded, and its totals, the title counted in the ad's tokens. The
// chunker's AdOf and roadmap 2026-0079's sieve both end so.
func Titled(id, title string, ss []sections.Section, cs []Chunk) Ad {
	if title != "" {
		cs = append([]Chunk{{Kind: Title, Use: Embed, Text: title, Tokens: Tokens(title), PlacedBy: "the ad's title field"}}, cs...)
	}
	return Totalled(Ad{ID: id, Title: title, Chunks: cs}, Whole(ss)+Tokens(title))
}

// withoutTitle returns cs without the first line of the first chunk to
// embed, the summary's, where that line is the title again ("Welder"),
// as the title chunk embeds it already; and without the chunk, if that
// was all of it (roadmap 2026-0071).
func withoutTitle(cs []Chunk, title string) []Chunk {
	key := headings.Key(title)
	i := slices.IndexFunc(cs, func(c Chunk) bool { return c.Use == Embed })
	if key == "" || i < 0 {
		return cs
	}
	first, rest, _ := strings.Cut(cs[i].Text, "\n")
	if headings.Key(first) != key {
		return cs
	}
	if rest == "" {
		return slices.Delete(cs, i, i+1)
	}
	if cs[i].Heading == first {
		cs[i].Heading = ""
	}
	cs[i].Text, cs[i].Tokens = rest, Tokens(rest)
	return cs
}

// outOfBenefits says whether a line among the benefits is applying or a
// notice, and which: by its opening (see internal/wording), or, within
// it, an agency's notice of what it is or a call to apply (roadmap
// 2026-0071, 2026-0072).
func outOfBenefits(p headings.Part) (sections.Kind, bool) {
	if kind, _, ok := wording.Of(p.Text); ok && boilerplateKind(kind) {
		return kind, true
	}
	switch {
	case agencyNotice.MatchString(p.Text):
		return sections.Legal, true
	case applyWithin.MatchString(p.Text):
		return sections.Apply, true
	}
	return "", false
}

// agencyNotice matches an agency's notice of what it is, "acting as an
// employment business": narrower than notice, as "act as a mentor" is a
// perk.
var agencyNotice = regexp.MustCompile(`(?i)\bemployment (agency|business)\b|\bconduct of employment agencies\b`)

// applyWithin matches a call to apply within a line: "Apply today or
// contact …", "Call James to discuss the role and apply."
var applyWithin = regexp.MustCompile(`(?i)\bapply (now|today|online|here|directly|via|through)\b|\bclick (on )?['"‘“]?apply\b|\bto discuss (the|this) (role|position|opportunity|vacancy)\b`)

// withoutRepeats returns cs with each embedded line that repeats one
// before it in the ad, or the title, left out, and a chunk left with no
// text dropped (finding 7 of roadmap 2026-0071's first round). A line
// that's a section's name ("Essential", "Desirable") may stand twice, as
// it heads a sub-list.
func withoutRepeats(cs []Chunk, title string) []Chunk {
	seen := map[string]bool{headings.Key(title): true}
	out := cs[:0]
	for _, c := range cs {
		if c.Use != Embed || c.Kind == Title {
			out = append(out, c)
			continue
		}
		var keep []string
		for _, l := range strings.Split(c.Text, "\n") {
			k := headings.Key(strings.TrimPrefix(l, "- "))
			if _, named := sections.Named(k); k != "" && !named {
				if seen[k] {
					continue
				}
				seen[k] = true
			}
			keep = append(keep, l)
		}
		if text := strings.Join(keep, "\n"); text != c.Text {
			if strings.TrimSpace(text) == "" {
				continue
			}
			c.Text, c.Tokens = text, Tokens(text)
		}
		out = append(out, c)
	}
	return out
}

// referral matches a referral scheme: "£100 Refer a Friend Scheme", "a
// £200 referral fee if you refer a teacher".
var referral = regexp.MustCompile(`(?i)\brefer(ring)?\s+(a\s+)?(friend|colleague|someone|teacher)s?\b|\breferral\s+(scheme|fee|bonus|reward|programme|program|incentive)s?\b`)

// lookingFor matches what a sentence that says what the job is says.
var lookingFor = regexp.MustCompile(`(?i)\b(looking for|recruiting|seeking|hiring|to join (our|the|their|a)|vacancy for|opportunity for (a|an))\b`)

// jobSentence reports whether s says what the job is: who's sought, in a
// word of the title. "TeacherActive … is looking for passionate Primary
// Teachers & NQTs to work in schools across Carmarthenshire", for
// "Primary Teachers Needed" (finding 11 of roadmap 2026-0071's first
// round).
func jobSentence(s, title string) bool {
	if title == "" || !lookingFor.MatchString(s) {
		return false
	}
	ws := contentWords(title)
	for w := range contentWords(s) {
		if ws[w] {
			return true
		}
	}
	return false
}

// notContent are words that say nothing of what a job is.
var notContent = map[string]bool{"the": true, "and": true, "for": true, "with": true, "our": true, "you": true,
	"your": true, "job": true, "role": true, "needed": true, "required": true, "wanted": true, "new": true, "urgently": true}

// contentWords returns the words of s that can say what a job is: three
// letters or more, a plural's s dropped.
func contentWords(s string) map[string]bool { return ContentWords(s) }

// ContentWords returns the words of s that can say what a job is, as
// contentWords says: exported for roadmap 2026-0079's sieve.
func ContentWords(s string) map[string]bool {
	ws := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r < 'a' || r > 'z' }) {
		if len(w) > 2 && !notContent[w] {
			ws[strings.TrimSuffix(w, "s")] = true
		}
	}
	return ws
}

// openingList returns the parts of a summary that are a list opening the
// ad, by their index: three or more short items, of at most nine words,
// with no sentence before them ("Immediate start", "Central London",
// "Part time post 3 days a week"). They're its terms (finding 8).
func openingList(ps []headings.Part) map[int]bool {
	start := 0
	for start < len(ps) && ps[start].Role == headings.Text && !ps[start].Item && len(strings.Fields(ps[start].Text)) < MinProseWords {
		start++
	}
	end := start
	for end < len(ps) && ps[end].Role == headings.Text && ps[end].Item && len(strings.Fields(ps[end].Text)) <= 9 {
		end++
	}
	if end-start < 3 {
		return nil
	}
	m := map[int]bool{}
	for j := start; j < end; j++ {
		m[j] = true
	}
	return m
}

// speaksAsEmployer matches a line that speaks as the employer does.
var speaksAsEmployer = regexp.MustCompile(`(?i)\b(we|we're|we've|we'll|our|us)\b`)

// employerPitch reports whether a line among the benefits, under a "Why
// …" heading, is the employer's account of itself, not a perk: prose that
// speaks as the employer, neither its setting nor worded as a benefit nor
// a line of facts ("At Acme, we are committed to …", not "We offer 25
// days holiday" said as "You'll get …"). Finding 6 of roadmap 2026-0071's
// first round.
func employerPitch(s sections.Section, p headings.Part, read factReader) bool {
	if first, _, _ := strings.Cut(headings.Key(s.Heading), " "); first != "why" {
		return false
	}
	if p.Role != headings.Text || p.Item || len(strings.Fields(p.Text)) < MinProseWords || !speaksAsEmployer.MatchString(p.Text) {
		return false
	}
	if kind, _, ok := wording.Of(p.Text); ok && kind == sections.Benefits {
		return false
	}
	return !bp.SettingLine(p.Text) && !factLine(p.Text, read.find(p.Text))
}

// Standard reports whether a section's heading only names its kind, in
// a phrase of headings.txt and no more ("Requirements", "The Role",
// "Key Responsibilities"), so that its chunk, of that kind, needn't say
// it again in its text; the chunk keeps it as its heading. "Essential"
// and "Desirable" mark a requirements chunk's sub-lists, so they stay,
// and so does a details section's heading, which may be a field's label
// (roadmap 2026-0071).
func Standard(s sections.Section) bool {
	key := headings.Key(s.Heading)
	kind, named := sections.Named(key)
	return named && s.Kind != sections.Details && kind != sections.Desirable && !strings.HasPrefix(key, "essential")
}

// Of returns an ad's sections as chunks; boilerplate says whether a text
// part was found to be boilerplate.
func Of(ss []sections.Section, boilerplate func(string) bool) []Chunk {
	return of(ss, boilerplate, "")
}

// of is Of, given the ad's title, so that a sentence saying what the job
// is can be told (see jobSentence).
func of(ss []sections.Section, boilerplate func(string) bool, title string) []Chunk {
	read := factReader{}
	var cs []Chunk
	var gathered []string                // the boilerplate of the embedded chunks, applying and legal text, and the unmapped text
	unmapped := 0                        // the unmapped text's tokens
	var found Chunk                      // the lines of facts taken from the chunks, and every field and fact
	worded := map[sections.Kind]*Chunk{} // lines placed by their wording, by kind
	var wordedKinds []sections.Kind      // in the order first found
	opened := false                      // a sentence of the summary has been read
	byWording := func(p headings.Part) bool {
		kind, phrase, ok := wording.Of(p.Text)
		if !ok {
			return false
		}
		if boilerplateKind(kind) {
			gathered = append(gathered, string(kind)+": "+p.Text)
			return true
		}
		w := worded[kind]
		if w == nil {
			w = &Chunk{Kind: kind, Use: use(kind)}
			worded[kind] = w
			wordedKinds = append(wordedKinds, kind)
		}
		w.Text += "\n" + line(p)
		if q := fmt.Sprintf("%q", phrase); !strings.Contains(w.PlacedBy, q) {
			w.PlacedBy += ", " + q
		}
		return true
	}
	takeWording := func(s sections.Section, p headings.Part) bool {
		// Only a summary's lines, and a role's list items: a role's own
		// prose says what the job is, and stays.
		return p.Role == headings.Text && (s.Kind == sections.Summary || s.Kind == sections.Role && p.Item) && byWording(p)
	}
	// The sentences of a details section, which isn't embedded, are: where
	// their wording places them, or with the summary (roadmap 2026-0070).
	moved := Chunk{Kind: sections.Summary, Use: Embed, PlacedBy: "sentences under a details heading, with the summary"}
	takeFacts := func(p headings.Part) bool {
		if p.Role != headings.Text {
			return false
		}
		fs := read.find(p.Text)
		if !factLine(p.Text, fs) {
			return false
		}
		found.Text += "\n" + line(p)
		found.Facts = append(found.Facts, listed(fs)...)
		return true
	}
	for i, s := range ss {
		placed := ""
		if s.Kind == sections.Unmapped {
			if kind, why := guess(ss, i, boilerplate, read); kind != "" {
				s.Kind, placed = kind, why
			} else {
				placed = why
			}
		}
		if s.Kind == sections.Unmapped {
			// Unmapped text the guess can't place goes to the boilerplate,
			// under its heading, with why it's left out; its fields stay, as
			// details.
			d := Chunk{Kind: sections.Details, Use: Metadata, Heading: s.Heading,
				PlacedBy: fmt.Sprintf("the fields under the unmapped heading %q", s.Heading)}
			var lines []string
			for _, p := range s.Parts {
				if p.Role == headings.Field {
					d.Fields = append(d.Fields, Field{Label: p.Key, Value: p.Value})
					lines = append(lines, line(p))
					continue
				}
				if takeFacts(p) {
					continue
				}
				gathered = append(gathered, fmt.Sprintf("unmapped %q (%s): %s", s.Heading, placed, p.Text))
				unmapped += Tokens(p.Text)
			}
			if len(d.Fields) > 0 {
				d.Text = strings.Join(lines, "\n")
				d.Tokens = Tokens(d.Text)
				cs = append(cs, d)
			}
			continue
		}
		if boilerplateKind(s.Kind) {
			// Applying and legal text is boilerplate, each line with its
			// kind; a field among it is the ad's, in the details.
			d := Chunk{Kind: sections.Details, Use: Metadata, Heading: s.Heading,
				PlacedBy: fmt.Sprintf("the fields under the %s heading %q", s.Kind, s.Heading)}
			var lines []string
			for _, p := range s.Parts {
				if p.Role == headings.Field {
					d.Fields = append(d.Fields, Field{Label: p.Key, Value: p.Value})
					lines = append(lines, line(p))
					continue
				}
				gathered = append(gathered, string(s.Kind)+": "+p.Text)
			}
			if len(d.Fields) > 0 {
				d.Text = strings.Join(lines, "\n")
				d.Tokens = Tokens(d.Text)
				cs = append(cs, d)
			}
			continue
		}
		kind := s.Kind
		if kind == sections.Company {
			// The employer's own words go with the summary: not about the
			// job, but close enough to it to be worth embedding, and the
			// standard half of them is found as boilerplate there.
			kind, placed = sections.Summary, cmp.Or(placed, placedBy(s))+", the employer's own words, with the summary"
		}
		c := Chunk{Kind: kind, Heading: s.Heading, PlacedBy: cmp.Or(placed, placedBy(s)), Use: use(kind)}
		var lines []string
		// A benefits section's heading only labels its perks, which the
		// chunk's kind says: "The Rewards", "Why This Role Stands Out"; a
		// company section's lines, but for its setting, are boilerplate.
		// A heading that only names a place is the job's location (finding
		// 5): "Warrington", in bold over the ad's opening.
		if s.Heading != "" && placeLine(s.Heading) {
			found.Fields = append(found.Fields, Field{Label: "location", Value: s.Heading})
		} else if s.Heading != "" && !Standard(s) && s.Kind != sections.Benefits && s.Kind != sections.Company {
			lines = append(lines, s.Heading)
		}
		header := map[int]bool{}
		if i == 0 && s.Kind == sections.Summary {
			header = openingList(s.Parts)
		}
		for j, p := range s.Parts {
			// A referral scheme is boilerplate, wherever it is, and its
			// reward no pay (finding 10 of roadmap 2026-0071's first round).
			if p.Role == headings.Text && referral.MatchString(p.Text) {
				gathered = append(gathered, string(s.Kind)+": "+p.Text)
				continue
			}
			// A list that opens the ad is its terms, in the details: a
			// place as its location, a perk or requirement where its
			// wording places it (finding 8).
			if header[j] {
				switch {
				case placeLine(p.Text):
					found.Fields = append(found.Fields, Field{Label: "location", Value: p.Text})
				case byWording(p):
				default:
					found.Text += "\n" + line(p)
					found.Facts = append(found.Facts, listed(read.find(p.Text))...)
				}
				continue
			}
			// The employer's account of itself is boilerplate, but for its
			// setting, which is about the job (roadmap 2026-0053), and a
			// sentence saying what the job is (finding 11); finding 6 of
			// roadmap 2026-0071's first round, the maintainer's choice.
			// Its list items stay, or go where their wording places them
			// (finding 12).
			if s.Kind == sections.Company && p.Role == headings.Text {
				if !p.Item && !bp.SettingLine(p.Text) && !jobSentence(p.Text, title) {
					gathered = append(gathered, string(sections.Company)+": "+p.Text)
					continue
				}
				if p.Item && byWording(p) {
					continue
				}
			}
			// A short line atop the ad, before its first sentence, that
			// states the job's terms is details: places as its location,
			// and a line with a term read in it as a line of facts, unless
			// it's one of the title's words ("Part-Time Flatbed Driver"),
			// which says what the job is. Its wording doesn't place it
			// first: "9-Month Contract" is a term, not a perk. Roadmap
			// 2026-0040's test set.
			if i == 0 && s.Kind == sections.Summary && !opened && p.Role == headings.Text && (p.Item || len(strings.Fields(p.Text)) < MinProseWords) {
				if placesLine(p.Text) {
					found.Fields = append(found.Fields, Field{Label: "location", Value: p.Text})
					continue
				}
				if fs := read.find(p.Text); termsLine(p.Text, fs, title) {
					found.Text += "\n" + line(p)
					found.Facts = append(found.Facts, listed(fs)...)
					continue
				}
			}
			// A lone line naming a place, atop the summary, before its
			// first sentence, is the job's location (finding 5).
			if s.Kind == sections.Summary && !opened && p.Role == headings.Text && !p.Item {
				if placeLine(p.Text) {
					found.Fields = append(found.Fields, Field{Label: "location", Value: p.Text})
					continue
				}
				opened = len(strings.Fields(p.Text)) >= MinProseWords
			}
			if s.Kind == sections.Details && p.Role == headings.Text && prose(p.Text, read.find(p.Text)) {
				// Its facts are listed in the details still.
				found.Facts = append(found.Facts, listed(read.find(p.Text))...)
				switch {
				case boilerplate(p.Text):
					gathered = append(gathered, string(s.Kind)+": "+p.Text)
				case !byWording(p):
					moved.Text += "\n" + line(p)
				}
				continue
			}
			// A line of the benefits that opens as applying or a notice
			// does ("Click APPLY now!", "Your data will be handled …")
			// goes there (roadmap 2026-0071).
			if s.Kind == sections.Benefits && p.Role == headings.Text && !p.Item {
				if k, ok := outOfBenefits(p); ok {
					gathered = append(gathered, string(k)+": "+p.Text)
					// Its facts likely of this job are listed, as other
					// boilerplate's are (roadmap 2026-0052).
					found.Facts = append(found.Facts, listed(boilerplateFacts(p.Text, read))...)
					continue
				}
				// And so is the employer's account of itself, under a "Why
				// …" heading (finding 6).
				if employerPitch(s, p, read) {
					gathered = append(gathered, string(sections.Company)+": "+p.Text)
					// Its facts likely of this job are listed, as other
					// boilerplate's are: pay said in a pitch is the job's.
					found.Facts = append(found.Facts, listed(boilerplateFacts(p.Text, read))...)
					continue
				}
			}
			// The company's lines of facts are the employer's, and stay.
			if c.Use == Embed && ((!aboutTheEmployer(s.Kind) && takeFacts(p)) || takeWording(s, p)) {
				continue
			}
			// Not the benefits: a job's perks are its own, however often
			// its employer repeats them (roadmap 2026-0072).
			// Nor a sentence saying what the job is, though an agency
			// repeats it (finding 11).
			if c.Use == Embed && s.Kind != sections.Benefits && p.Role == headings.Text && boilerplate(p.Text) && !jobSentence(p.Text, title) {
				gathered = append(gathered, string(s.Kind)+": "+p.Text) // the gathered lines are a list
				// Its facts likely of this job are listed in the details,
				// but not those of what the employer says of itself.
				if !aboutTheEmployer(s.Kind) {
					found.Facts = append(found.Facts, listed(boilerplateFacts(p.Text, read))...)
				}
				continue
			}
			if p.Role == headings.Field {
				f := Field{Label: p.Key, Value: p.Value}
				// A field is metadata wherever it's written, so the details
				// list it too, without its text, which stays where it is;
				// but the title, which the title chunk embeds, isn't
				// embedded again (see AdOf).
				if s.Kind != sections.Details {
					found.Fields = append(found.Fields, f)
				}
				// Nor is a field among the benefits, a term of the job, not
				// a perk: "Hours: 8:30am - 5pm", "Ref: GC93845".
				if c.Use == Embed && (titleLabels[p.Key] || s.Kind == sections.Benefits) {
					// Its facts are listed still: "Position: Permanent".
					if !aboutTheEmployer(s.Kind) {
						found.Facts = append(found.Facts, listed(read.find(p.Text))...)
					}
					continue
				}
				c.Fields = append(c.Fields, f)
			}
			// So is a fact: a working pattern in the role, or salary in
			// the benefits, is listed in the details as well. Not from what
			// the employer says of itself or of applying, though: there
			// "temporary, contract and permanent roles" are an agency's, and
			// "within 48 hours" a reply's.
			if s.Kind != sections.Details && !aboutTheEmployer(s.Kind) {
				found.Facts = append(found.Facts, listed(read.find(p.Text))...)
			}
			lines = append(lines, line(p))
		}
		if len(lines) == 0 {
			continue // all of it went to the details, the boilerplate or the title
		}
		c.Text = strings.Join(lines, "\n")
		c.Tokens = Tokens(c.Text)
		if c.Kind == sections.Details {
			for _, l := range lines {
				c.Facts = append(c.Facts, listed(read.find(l))...)
			}
		}
		cs = append(cs, c)
	}
	for _, k := range wordedKinds {
		w := worded[k]
		w.Text = strings.TrimPrefix(w.Text, "\n")
		w.Tokens = Tokens(w.Text)
		w.PlacedBy = "lines placed by their wording (openings.txt): " + strings.TrimPrefix(w.PlacedBy, ", ")
		cs = append(cs, *w)
	}
	if moved.Text != "" {
		moved.Text = strings.TrimPrefix(moved.Text, "\n")
		moved.Tokens = Tokens(moved.Text)
		cs = append(cs, moved)
	}
	all := slices.Clone(found.Facts)
	for _, c := range cs {
		if c.Kind == sections.Details {
			all = append(all, c.Facts...)
		}
	}
	for i := range cs {
		if cs[i].Kind == sections.Details {
			cs[i].Facts = givenWay(cs[i].Facts, all)
		}
	}
	found.Facts = once(givenWay(found.Facts, all), cs)
	if more := slices.Concat(givenWay(bareTargets(ss), all), arrangements(ss), checks(ss)); len(more) > 0 {
		// Onto the ad's own details, if it has nothing else to list.
		own := slices.IndexFunc(cs, func(c Chunk) bool { return c.Kind == sections.Details })
		if own >= 0 && found.Text == "" && len(found.Fields) == 0 && len(found.Facts) == 0 {
			cs[own].Facts = append(cs[own].Facts, more...)
		} else {
			found.Facts = append(found.Facts, more...)
		}
	}
	if found.Text != "" || len(found.Fields) > 0 || len(found.Facts) > 0 {
		found.Kind, found.Use = sections.Details, Metadata
		found.Text = strings.TrimPrefix(found.Text, "\n")
		found.Tokens = Tokens(found.Text)
		found.PlacedBy = "lines of facts, read by the facts grammars (pay, hours, work pattern, schedule, location), and the fields and facts of the chunks above, which keep them; and, read from all the ad's sentences, remote or hybrid, the checks the job requires, and on-target pay with no currency sign"
		cs = append(cs, found)
	}
	// What says what the job is comes first, in that order; the rest
	// keep the ad's order, and the boilerplate comes last.
	cs = together(cs)
	slices.SortStableFunc(cs, func(a, b Chunk) int { return first(a.Kind) - first(b.Kind) })
	if len(gathered) > 0 {
		text := strings.Join(gathered, "\n")
		cs = append(cs, Chunk{
			Kind: Boilerplate, Use: LeaveOut, Text: text, Tokens: Tokens(text), Unmapped: unmapped,
			PlacedBy: "found as boilerplate in the chunks above (more often outside the sections about the job, in the footers that end ads, or in ads for five groups of titles or more), applying and legal text, by its heading or its opening, or under a heading of no known kind the guess left out",
		})
	}
	return cs
}

// factLine reports whether a line, with the facts fs found in it, is a
// line of facts, to be details. One with a postcode in it, of at most 30
// words, is. Otherwise it must start with a fact, in its first three
// words, be at most 25 words, and not be a sentence or a question; and if
// its only facts are work patterns, words such as "contract" and
// "temporary" that sentences use too, they must be all of it, or set
// apart by "|", "," or "/" from at most two other words. "50,000pa +
// excellent bonus" and "Bromsgrove | Full-time | Permanent" are lines of
// facts; "This is a permanent role working with…" and "Contract
// administration" aren't.
func factLine(text string, fs []facts.Fact) bool { return FactLine(text, fs) }

// FactLine reports whether a line, with the facts fs read in it, is a
// line of facts, to be details, as factLine says: exported for roadmap
// 2026-0079's sieve.
func FactLine(text string, fs []facts.Fact) bool {
	text = strings.TrimSpace(text)
	words := strings.Fields(text)
	if len(fs) == 0 || strings.HasSuffix(text, "?") {
		return false
	}
	for _, f := range fs {
		if f.Kind == "location" && len(words) <= 30 {
			return true
		}
	}
	sentence := strings.Contains(text, ". ") || strings.HasSuffix(text, ".") && len(words) > 10
	runes := []rune(text)
	before := len(strings.Fields(string(runes[:min(fs[0].From, len(runes))])))
	if sentence || before >= 3 || len(words) > 25 {
		return false
	}
	if slices.ContainsFunc(fs, func(f facts.Fact) bool { return f.Kind != "pattern" }) {
		return true
	}
	rest := text
	for _, f := range fs {
		rest = strings.Replace(rest, f.Text, " ", 1)
	}
	others := 0
	for _, w := range strings.Fields(rest) {
		if strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			others++
		}
	}
	return others == 0 || others <= 2 && strings.ContainsAny(rest, "|,/")
}

// termsLine reports whether a short line atop the ad, with the facts fs
// read in it, states the job's terms: a term other than a work pattern
// ("Typical Shifts are 7.30am-2.30pm", "Administrator | Crawley |
// £30,000"), or a work pattern in a line of none of the title's words
// ("Harrow - Full-Time - October Start", not "Part-Time Flatbed Driver"
// for a Flatbed Driver), the pattern's own words aside. Not a question.
func termsLine(text string, fs []facts.Fact, title string) bool { return TermsLine(text, fs, title) }

// TermsLine reports whether a short line atop the ad states the job's
// terms, as termsLine says: exported for roadmap 2026-0079's sieve.
func TermsLine(text string, fs []facts.Fact, title string) bool {
	if len(fs) == 0 || strings.HasSuffix(strings.TrimSpace(text), "?") {
		return false
	}
	if slices.ContainsFunc(fs, func(f facts.Fact) bool { return f.Kind != "pattern" }) {
		return true
	}
	rest := text
	for _, f := range fs {
		rest = strings.Replace(rest, f.Text, " ", 1)
	}
	ws := contentWords(title)
	for w := range contentWords(rest) {
		if ws[w] {
			return false
		}
	}
	return true
}

// readOnce turns on reading each line's facts once per ad: the chunker
// asks for some lines' facts two or three times, to place a section, to
// gather lines of facts, and to list every fact in the details. Tests
// turn it off to check it changes nothing.
var readOnce = true

// factReader reads the facts of an ad's lines, each line once (see
// readOnce). Make one with factReader{}: a nil one can't keep what it
// reads.
type factReader map[string][]facts.Fact

// find returns line's facts, as facts.Find does, each call a copy of its
// own, as placeless changes what it's given. The copy is shallow: the
// facts' Values are shared, and nothing changes them.
func (r factReader) find(line string) []facts.Fact {
	if !readOnce {
		return facts.Find(line)
	}
	fs, ok := r[line]
	if !ok {
		fs = facts.Find(line)
		r[line] = fs
	}
	return slices.Clone(fs)
}

// placeless returns facts without where they were in their line, which a
// chunk's reader has no use for.
func placeless(fs []facts.Fact) []facts.Fact {
	for i := range fs {
		fs[i].From = 0
	}
	return fs
}

// listed returns a line's facts as the details list them: without where
// they were in it, and without remote and hybrid, which are read of a
// whole sentence (see arrangements).
func listed(fs []facts.Fact) []facts.Fact { return placeless(arrangementless(fs)) }

// FieldFacts returns the facts of a field's line, as the details list
// them, for a field in a section of kind k: none in what the employer
// says of itself or of applying, as the chunker reads them.
func FieldFacts(k sections.Kind, line string) []facts.Fact {
	if aboutTheEmployer(k) {
		return nil
	}
	return listed(facts.Find(line))
}

// together returns cs with an ad's chunks of each kind made one, where
// the first of them stands: two summaries, the ad's own details and those
// gathered from its other sections, the requirements and the desirable
// (which join the requirements, so that "Essential" and "Desirable" are
// its sub-lists). Each chunk's heading is a line over its own lines,
// "Desirable" over desirable lines with none, what placed each is said in
// turn, and each fact is listed once.
func together(cs []Chunk) []Chunk {
	group := func(k sections.Kind) sections.Kind {
		if k == sections.Desirable {
			return sections.Requirements
		}
		return k
	}
	parts := map[sections.Kind][]Chunk{}
	var out []Chunk
	for _, c := range cs {
		g := group(c.Kind)
		if len(parts[g]) == 0 {
			out = append(out, Chunk{Kind: g}) // where the first of them stands
		}
		parts[g] = append(parts[g], c)
	}
	for i, c := range out {
		ps := parts[c.Kind]
		if len(ps) == 1 {
			out[i] = ps[0]
			continue
		}
		// The desirable come after the requirements, those placed by their
		// wording too.
		slices.SortStableFunc(ps, func(a, b Chunk) int {
			return cmp.Compare(boolInt(a.Kind == sections.Desirable), boolInt(b.Kind == sections.Desirable))
		})
		r := Chunk{Kind: c.Kind, Use: ps[0].Use}
		var texts, placed []string
		for _, p := range ps {
			text := p.Text
			if p.Heading == "" && p.Kind == sections.Desirable {
				text = "Desirable\n" + text
			}
			if text != "" {
				texts = append(texts, text)
			}
			placed = append(placed, p.PlacedBy)
			r.Fields = append(r.Fields, p.Fields...)
			r.Facts = append(r.Facts, p.Facts...)
			r.Unmapped += p.Unmapped
		}
		r.Text = strings.Join(texts, "\n")
		r.Tokens = Tokens(r.Text)
		r.PlacedBy = strings.Join(placed, "; ")
		r.Facts = once(r.Facts, nil)
		out[i] = r
	}
	return out
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// once returns fs with each fact listed once, by its kind and values, and
// none the details chunks in cs list already: an ad states its pay, or that
// the job is full time, in more than one place, and writes it differently
// ("Full Time", "full-time"), but the values are the same.
func once(fs []facts.Fact, cs []Chunk) []facts.Fact {
	key := func(f facts.Fact) string {
		ks := slices.Sorted(maps.Keys(f.Values))
		var b strings.Builder
		b.WriteString(f.Kind)
		for _, k := range ks {
			b.WriteString("\x00" + k + "=" + f.Values[k])
		}
		return b.String()
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if c.Kind == sections.Details {
			for _, f := range c.Facts {
				seen[key(f)] = true
			}
		}
	}
	var out []facts.Fact
	for _, f := range fs {
		if k := key(f); !seen[k] {
			seen[k] = true
			out = append(out, f)
		}
	}
	return out
}

// titleLabels are the labels of fields that give the job's title.
var titleLabels = map[string]bool{"job title": true, "job role": true, "position": true, "role": true}

// aboutTheEmployer reports whether a kind of section is about the employer
// or applying, not the job: its facts are seldom the job's.
func aboutTheEmployer(k sections.Kind) bool {
	return k == sections.Company || k == sections.Apply || k == sections.Legal
}

// boilerplateKind reports whether text of kind k is boilerplate whatever
// it says: applying and legal text, the same for any job, as far as
// search is concerned.
func boilerplateKind(k sections.Kind) bool {
	return k == sections.Apply || k == sections.Legal
}

// firsts are the kinds of chunk that come first, in this order.
var firsts = []sections.Kind{sections.Summary, sections.Role, sections.Responsibilities, sections.Requirements}

// first returns a chunk's place among the firsts, or after them.
func first(k sections.Kind) int {
	if i := slices.Index(firsts, k); i >= 0 {
		return i
	}
	return len(firsts)
}

// line returns a part's text as a line of a chunk: an item of a list as
// an entry, "- " first.
func line(p headings.Part) string {
	if p.Item {
		return "- " + p.Text
	}
	return p.Text
}

// Tokens returns about how many tokens text is: four for every three
// words, a word being something with a letter or figure in it, so that a
// list's "- " isn't one.
func Tokens(text string) int {
	n := 0
	for _, w := range strings.Fields(text) {
		if strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			n++
		}
	}
	return (n*4 + 1) / 3 // to the nearest
}

// Whole returns about how many tokens an ad's sections are, all of them:
// the whole ad, as an embedding of it would take it.
func Whole(ss []sections.Section) int {
	n := 0
	for _, s := range ss {
		n += Tokens(s.Heading)
		for _, p := range s.Parts {
			n += Tokens(p.Text)
		}
	}
	return n
}

// use says what's done with a section of kind.
func use(kind sections.Kind) string {
	switch kind {
	case sections.Summary, sections.Role, sections.Responsibilities, sections.Requirements, sections.Desirable,
		sections.Benefits: // what a job offers is part of what a search finds (roadmap 2026-0072)
		return Embed
	case sections.Details:
		return Metadata
	}
	return LeaveOut
}

// guess places ss[i], an unmapped section, by what it says, rather than
// leaving all of it out. The evidence is weighed in this order. When at
// least half its lines open as one kind's do (see internal/wording), and
// fewer than half are boilerplate, it's that kind, and why says so:
// "guessed requirements: 5 of its 7 lines open as requirements do"; the
// first kind by name wins a tie. It's left out, kind "", when at least
// half its lines are boilerplate, its heading speaks for the advertiser
// ("we", "our"), or it comes after the ad's apply or legal text, or when
// it has no lines of text, only fields or facts; and why says which. A
// label over a short value is details. Otherwise it's the summary.
func guess(ss []sections.Section, i int, boilerplate func(string) bool, read factReader) (kind sections.Kind, why string) {
	s := ss[i]
	counts := map[sections.Kind]int{}
	phrases := map[sections.Kind][]string{}
	lines, repeated := 0, 0
	for _, p := range s.Parts {
		if p.Role != headings.Text || factLine(p.Text, read.find(p.Text)) {
			continue
		}
		lines++
		if boilerplate(p.Text) {
			repeated++
		}
		// Applying and notices place a line of the benefits (see
		// outOfBenefits), not a whole section: "Apply now" can close a
		// section about the candidate.
		if k, phrase, ok := wording.Of(p.Text); ok && k != sections.Apply && k != sections.Legal {
			counts[k]++
			if q := fmt.Sprintf("%q", phrase); !slices.Contains(phrases[k], q) && len(phrases[k]) < 3 {
				phrases[k] = append(phrases[k], q)
			}
		}
	}
	var best sections.Kind
	for _, k := range slices.Sorted(maps.Keys(counts)) {
		if counts[k] > counts[best] {
			best = k
		}
	}
	if lines > 0 && 2*counts[best] >= lines && 2*repeated < lines {
		return best, fmt.Sprintf("guessed %s: %d of its %d lines open as %s do (%s)",
			best, counts[best], lines, best, strings.Join(phrases[best], ", "))
	}
	switch {
	case lines > 0 && 2*repeated >= lines:
		return "", "mostly boilerplate"
	case speaksForAdvertiser(s.Heading):
		return "", "the advertiser's"
	case slices.ContainsFunc(ss[:i], func(t sections.Section) bool { return t.Kind == sections.Apply || t.Kind == sections.Legal }):
		return "", "after applying"
	case lines == 0:
		return "", "no text" // only fields or facts, which have places of their own
	case labelled(s):
		return sections.Details, "guessed details: a label, with a short value under it"
	}
	// Read by eye, most of what's left is about the job: its pitch,
	// duties and requirements in words openings.txt doesn't have.
	return sections.Summary, "guessed summary: nothing says it isn't about the job"
}

// advertiserWords are the words of a heading that speaks for the
// advertiser: "We're the AA", "Our Commitment", "Why choose us?";
// advertiserOpenings, how one opens: "Who are Acme?", "Join Acme".
var (
	advertiserWords    = map[string]bool{"we": true, "we're": true, "we've": true, "our": true, "us": true}
	advertiserOpenings = []string{"who are ", "join "}
)

func speaksForAdvertiser(heading string) bool {
	key := headings.Key(heading)
	return slices.ContainsFunc(strings.Fields(key), func(w string) bool { return advertiserWords[w] }) ||
		slices.ContainsFunc(advertiserOpenings, func(o string) bool { return strings.HasPrefix(key, o) })
}

// MaxLabelledWords is the most words under a heading ending in a colon
// for the section to be a label and its value: "IR35 Status:" over
// "Inside IR35".
const MaxLabelledWords = 15

// labelled reports whether s is a label and its value, split by the
// markup: a heading ending in a colon, over a line or two of at most
// MaxLabelledWords words in all.
func labelled(s sections.Section) bool {
	if !strings.HasSuffix(strings.TrimSpace(s.Heading), ":") || len(s.Parts) == 0 || len(s.Parts) > 2 {
		return false
	}
	words := 0
	for _, p := range s.Parts {
		words += len(strings.Fields(p.Text))
	}
	return words <= MaxLabelledWords
}

// placedBy says what gave a section its kind.
func placedBy(s sections.Section) string {
	switch {
	case s.Heading == "":
		return "nothing before it: summary by default"
	case s.ByName:
		if _, ok := sections.Named(headings.Key(s.Heading)); ok {
			return fmt.Sprintf("the line %q: exactly a section's name", s.Heading)
		}
		return fmt.Sprintf("the line %q, before a list: %s", s.Heading, sections.Explain(headings.Key(s.Heading)))
	}
	return fmt.Sprintf("the heading %q: %s", s.Heading, sections.Explain(headings.Key(s.Heading)))
}

// MinProseWords is the fewest words a line has to be a sentence, prose,
// not a term or a list's item: for a details section's lines to be
// embedded (see prose), and for the sieve's tests of an ad's header, its
// subject and its order.
const MinProseWords = 8

// prose reports whether a line of a details section, with its facts fs,
// is a sentence: at least MinProseWords words, and not a line of facts.
func prose(line string, fs []facts.Fact) bool { return Prose(line, fs) }

// Prose reports whether a line of a details section, with its facts fs,
// is a sentence, as prose says: exported for roadmap 2026-0079's sieve.
func Prose(line string, fs []facts.Fact) bool {
	return len(strings.Fields(line)) >= MinProseWords && !factLine(line, fs)
}
