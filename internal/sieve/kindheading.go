package sieve

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// Headings that only name their chunk's kind (roadmap 2026-0091): left
// out of the chunk's text, however they're worded, as the chunk opens
// with its kind instead (kindTitle). "Your responsibilities will
// include:", "Skills & Experience", "In return for the above you can
// expect to receive:" say nothing "Role", "Requirements" or "Benefits"
// doesn't; "Safeguarding and DBS Compliance" and "Where you'll work" do,
// and stay.

// The chunk's kind is said by the normalised view, as its heading, not
// in the chunk's text (D3, as revised).

// fillers are the words a heading that only names its kind may have
// beside its kind's phrases: determiners, pronouns, and the verbs that
// introduce a list (D2's rule).
var fillers = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an the our your their my this these
		key main core primary principal general typical day to day
		and & / of for in on with as at by from
		you you'll youll you're we we're we'll we've i i'm it it's
		will would may might can could should shall must
		is are be being been have has having get gets getting
		include includes including involve involves involving
		cover covers covering consist consists
		need needs needed require requires required
		expect expecting receive receiving offer offering offered
		bring bringing do doing be looking look seek seeking want wanting
		ideally also typically usually provide providing
		what who whom which that someone candidate person individual
		return above below following list`) {
		fillers[w] = true
	}
}

// chunkKinds are the kinds of section whose phrases name each embedded
// chunk.
var chunkKinds = map[sections.Kind][]sections.Kind{
	sections.Summary:      {sections.Summary},
	sections.Role:         {sections.Role, sections.Responsibilities},
	sections.Requirements: {sections.Requirements},
	sections.Benefits:     {sections.Benefits},
}

// onlyNamesKind reports whether a section's heading only names the kind
// k of the chunk it's in: its key, once its fillers are gone, is nothing,
// in a section of that kind or a heading learned as that kind ("what do
// you need", "you should also have": learned, D2's model), or is made of phrases of known kinds, one of
// them k's ("skills experience", "pay benefits"). A heading of the
// desirable marks where the desirable begin, so stays to subheaded, as
// do the essential's; and a details heading, which may be a field's
// label, is left as chunk.Standard has it.
func onlyNamesKind(s sections.Section, k sections.Kind, learned map[string]sections.Kind) bool {
	own := chunkKinds[k]
	key := headings.Key(s.Heading)
	if own == nil || key == "" || s.Kind == sections.Desirable || strings.HasPrefix(key, "essential") || strings.HasPrefix(key, "desirable") {
		return false
	}
	var rest []string
	for _, w := range strings.Fields(key) {
		if !fillers[w] {
			rest = append(rest, w)
		}
	}
	if len(rest) == 0 {
		return slices.Contains(own, s.Kind) || slices.Contains(own, learned[key])
	}
	named := func(phrase string) (sections.Kind, bool) { return sections.Named(phrase) }
	if kind, ok := named(strings.Join(rest, " ")); ok {
		return slices.Contains(own, kind)
	}
	mine := false
	for _, w := range rest {
		kind, ok := named(w)
		if !ok || kind == sections.Desirable {
			return false
		}
		mine = mine || slices.Contains(own, kind)
	}
	return mine
}

// subheadings are the standard subheadings a chunk's text may hold.
var subheadings = map[string]bool{"Responsibilities": true, "Essential": true, "Desirable": true}

// spaced returns a chunk's lines with a blank line before each standard
// subheading, but at the chunk's start, and after it, so that it stands
// apart from the text it heads. The chunk's kind isn't in its text: the
// normalised view shows it as a heading, the subheadings under it (the
// maintainer, 2026-12-10, revising D3).
func spaced(ls []string) []string {
	var out []string
	for i, l := range ls {
		if !subheadings[l] {
			// A list ended, and another starts after what follows it:
			// one blank line between them (the maintainer, 2026-12-10).
			if i > 0 && !strings.HasPrefix(l, "- ") && strings.HasPrefix(ls[i-1], "- ") && laterList(ls[i+1:]) && out[len(out)-1] != "" {
				out = append(out, "")
			}
			out = append(out, l)
			continue
		}
		if i > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
		out = append(out, l, "")
	}
	return out
}

// work matches a heading's key that names the job's work.
var work = regexp.MustCompile(`\b(day to day|be doing|you'll do|you will do|typical day|a day in the life)\b`)

// namesWork reports whether a role section's heading names the work it
// heads, the responsibilities: "Your Day-to-Day", "Duties will include:".
func namesWork(s sections.Section) bool {
	return s.Kind == sections.Responsibilities || work.MatchString(headings.Key(s.Heading))
}

// nakedEssential returns a requirements chunk's lines with "Essential"
// over them where they open with a list, whatever follows, and no
// "Essential" is said: as a role that opens with a list is under
// "Responsibilities" (the maintainer, 2026-12-10).
func nakedEssential(ls []string) []string {
	if len(ls) == 0 || slices.Contains(ls, "Essential") {
		return ls
	}
	// A list that opens the requirements is their essential, whatever
	// follows it (the maintainer, 2026-12-10), as a role's opening list
	// is its responsibilities.
	if !strings.HasPrefix(ls[0], "- ") {
		return ls
	}
	return append([]string{"Essential"}, ls...)
}

// welcomesExperience reports whether a line welcomes applicants by the
// experience they'd bring: who'd suit, desirable (roadmap 2026-0085, D2),
// as the grammars' whoSuits cue reads it.
func welcomesExperience(line string) bool {
	// A line ending in a colon introduces a list of the experience it
	// welcomes: moved alone, it would leave the list behind.
	return welcomeExperience.MatchString(line) && !introducesWelcomed(line)
}

// introducesWelcomed reports whether a welcome of experience is one
// sentence ending in a colon, introducing the list of what it welcomes,
// which it stays with. A colon after a later sentence ("… or Job Coach.
// Perks and benefits:") introduces something else.
func introducesWelcomed(line string) bool {
	t := strings.TrimSpace(line)
	return welcomeExperience.MatchString(t) && strings.HasSuffix(t, ":") && !strings.Contains(t, ". ")
}

var welcomeExperience = regexp.MustCompile(`(?i)^\W*we (?:also |would |'d |will )?(?:(?:particularly|especially|also|warmly) )?welcome (?:applications|applicants|candidates) from (?:[\w\-,]+ ){0,3}(?:with|who have) (?:[\w\-,]+ ){0,2}(?:experience|lived experience|knowledge|a background|backgrounds|degree|qualification|qualifications|skills)\b`)

// aboutAdvertiser reports whether a heading names only the advertiser,
// an agency or the employer, saying nothing of the job: "About
// [Agency]", "Who are [Agency]?", "Why work with us?", "[Name]
// Recruitment", "Safeguarding Statement". It's left unsaid, its lines
// placed by their own kinds (roadmap 2026-0103). "About the role",
// "About you" and the like name the job, and stay.
func aboutAdvertiser(h string) bool {
	h = strings.TrimSpace(h)
	if advertiserName.MatchString(h) || safeguardingStatement.MatchString(h) {
		return true
	}
	if m := whyName.FindStringSubmatch(h); m != nil {
		// "Why [Agency]?", not "Why This Role?", "Why Supply?" or "Why
		// Join This School?", which speak of the job.
		w := strings.ToLower(strings.Fields(m[1])[0])
		switch w {
		case "this", "the", "you", "your", "consider", "apply", "join", "work", "choose", "supply", "should", "is", "are", "do", "now", "a", "an":
		default:
			return true
		}
	}
	m := aboutWho.FindStringSubmatch(h)
	if m == nil {
		return false
	}
	rest := strings.ToLower(strings.Trim(m[1], " ?:!.-"))
	if rest == "" {
		return false
	}
	first := strings.TrimFunc(strings.Fields(rest)[0], func(r rune) bool { return !unicode.IsLetter(r) })
	for _, w := range []string{"the", "you", "this", "role", "job", "candidate", "position", "opportunit", "what", "how", "they", "we"} {
		// A prefix, as a heading run into its text ("About YouTo be
		// successful…") or with its comma ("About You, as a…") still
		// names the job.
		if strings.HasPrefix(first, w) {
			return false
		}
	}
	return true
}

var (
	aboutWho              = regexp.MustCompile(`(?i)^\W*(?:about|who (?:are|is)|why (?:work|join|choose)(?: (?:with|for|at))?)\s+(.+)$`)
	advertiserName        = regexp.MustCompile(`^[A-Z][\w&'.]*(?: [A-Z][\w&'.]*){0,3} (?:Recruitment|Education|Staffing|People|Resourcing|Personnel)(?: (?:Ltd|Limited|Group))?\W*$`)
	whyName               = regexp.MustCompile(`^\W*Why ([A-Za-z0-9][\w&'.-]*(?: [A-Z][\w&'.-]*){0,3})\?$`)
	safeguardingStatement = regexp.MustCompile(`(?i)^\W*safeguarding statement\W*$`)
)

// laterList reports whether a list starts in ls before a subheading,
// which sets itself apart.
func laterList(ls []string) bool {
	for _, l := range ls {
		if subheadings[l] {
			return false
		}
		if strings.HasPrefix(l, "- ") {
			return true
		}
	}
	return false
}
