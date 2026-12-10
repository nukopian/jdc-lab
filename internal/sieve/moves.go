package sieve

import (
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/grammars"
	"github.com/nukopian/jdc-lab/internal/sentences"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/nukopian/jdc-lab/internal/sections"
)

// Moves between the summary and the role, once every line is placed, as
// only then is it known what each chunk holds. They move whole lines and
// write nothing of their own: no heading, nor a line the ad didn't have.

var (
	// taskCue opens a paragraph about the task, the role or the person
	// doing the work (roadmap 2026-0098, D1): "You will supervise…", "In
	// this varied role you will act as…", "The role will be mainly…", "The
	// successful candidate will be responsible for…".
	taskCue = regexp.MustCompile(`(?i)^(?:in (?:this|the|your) (?:\w+ ){0,3}(?:role|position|job),? you(?:'ll| will)|you(?:'ll| will) (?:also )?(?:be (?:responsible|accountable|tasked|involved|leading|managing|supporting|delivering|carrying out|overseeing|coordinating|co-ordinating|teaching|selling|travelling|undertaking|providing|developing|maintaining|handling|processing|preparing|installing|servicing|repairing|assisting)|supervise|manage|lead|oversee|deliver|support|carry out|provide|ensure|assist|take (?:charge|ownership|responsibility)|report|coordinate|co-ordinate|plan|maintain|work (?:closely|alongside|across|on|as)|play|act as|have responsibility|drive|develop|run|handle|assess|combine|teach|install|service|repair|inspect|prepare|process|undertake|represent)\b|the (?:role|position|job|post)(?: of [^,.]{2,60})? (?:will|involves|includes|is responsible|is to|requires you to|covers|focuses|sits)|the successful (?:candidate|applicant|\w+(?: \w+)?) will (?:be (?:responsible|accountable|tasked)|lead|manage|oversee|supervise|support|deliver)|as (?:a|an|the|our) [^,.]{2,60},? you(?:'ll| will) (?:be (?:responsible|accountable|tasked)|lead|manage|oversee|supervise|support|deliver|carry out|work|provide|ensure|take|report|coordinate|plan)\b)`)
	// notTask marks what such an opening says of the candidate, the offer
	// or the job's terms, not the task: "You will have…", "You'll be
	// joining…", "The role will suit…", "The role will be 21 hours per
	// week", "…based from their Leeds office" (as the judged sample
	// of 2026-12-10 showed).
	notTask = regexp.MustCompile(`(?i)\byou(?:'ll| will) (?:also |then |initially )?(?:have|need|hold|possess|bring|ideally|be (?:a|an|the|someone|able|joining|rewarded|paid|offered|given|entitled|eligible|based|part|comfortable|confident|experienced|qualified|expected to have)|join|receive|get|enjoy|benefit|earn|gain|love|thrive|feel|find|want|know|already|reap)\b|\b(?:will|would) suit\b|\b\d+(?:\.\d+)? (?:hours|days|hrs)\b|\b(?:hours|days) (?:per|a) week\b|\bbased (?:from|at|in|out of)\b`)
	// clientCue marks a paragraph about the client or employer, though it
	// opens as a task's would (D1): "You'll be working for an innovative
	// start-up…", "…join our…".
	clientCue = regexp.MustCompile(`(?i)\b(?:working for|work for|you(?:'ll| will) be joining|join(?:ing)? (?:our|their|the|a|an)\b|our client|the client is|the company is|the business is|working with (?:a|an|the) (?:leading|major|well|established|growing|national|global|large))`)
	// framingCue opens a line that frames the job, what it is (roadmap
	// 2026-0100, D1): "This is a casual, part-time role…", "As a Bank Care
	// Assistant at our care home, you'll…", "We are looking for a…",
	// "Acme is recruiting a…".
	framingCue = regexp.MustCompile(`(?i)^(?:this is an? |this (?:role|position|job|post|vacancy) is |as an? [^,.]{2,80}?(?: (?:at|with|for|in|within) [^,.]{2,80}?)?, you(?:'ll| will) |we are (?:currently )?(?:looking for|seeking|recruiting|hiring)\b|we're (?:currently )?(?:looking for|seeking|recruiting|hiring)\b|we have an? (?:exciting |fantastic |great |new )?(?:opportunity|vacancy|opening)\b|an? (?:exciting |fantastic |great |new )?(?:opportunity|vacancy) (?:has arisen|is available|exists)\b|[A-Z][\w&'.-]*(?: [A-Z][\w&'.-]*){0,5} (?:is|are) (?:currently )?(?:looking for|seeking|recruiting|hiring)\b|(?:the|our) (?:business|company|client|organisation|organization|firm|practice|group|consultancy|school|trust|charity|home|hospital|team) (?:is|are|has|have|delivers|provides|specialises|specializes|operates|offers|was|works|employs)\b)`)
	// benefitsLabel opens a summary line that's the benefits, by its label:
	// "Benefits: Car allowance & Comprehensive benefits package" (the
	// maintainer, on the before and afters of 2026-12-10).
	benefitsLabel = regexp.MustCompile(`(?i)^(?:benefits|perks|package|salary (?:&|and) benefits|what we offer|rewards?)\s*:`)
)

// prose reports whether an entry is a line of prose, said.
func prose(e entry) bool { return !e.heading && !e.item && e.text != "" }

// closer marks a paragraph that closes a summary, which a walk back over
// it steps past and leaves: the job's terms ("This vacancy is for a
// full-time position, based at our Northampton office."), who'd suit
// ("This role would suit someone with stores experience…"), the client's
// pitch ("In return, my client offers…"), an opportunity's pitch (the
// maintainer, 2026-12-10, revising D2).
var closer = regexp.MustCompile(`(?i)\b(?:would suit|will suit|ideal (?:for|opportunity|candidate|role)|this (?:vacancy|role|position|job) is (?:for |a |an )?(?:full|part)[- ]time|(?:full|part)[- ]time (?:position|role|job|post)|permanent (?:position|role|contract)|based (?:at|in|from|out of)|in return|(?:excellent|fantastic|great|exciting|rare|ideal) opportunity|my client|our client|apply (?:now|today)|interested\?)`)

// intro matches a line that introduces the role's list: "As the
// Construction Manager your responsibilities will include but are not
// limited to:", which moves with the task's paragraphs and heads the list.
var intro = regexp.MustCompile(`(?i)(?:responsibilit|duties|dut(?:y|ies)|will include|will involve|tasks|you will|you'll)[^.]*:\s*$`)

// task reports whether a summary paragraph is about the task, by the cue.
func task(e entry) bool {
	return prose(e) && taskCue.MatchString(e.text) && !notTask.MatchString(e.text) && !clientCue.MatchString(e.text)
}

// rolesProseFromSummary moves to the head of a role that is a list alone
// the summary's last paragraphs about the task: working back from its
// end, past the paragraphs that close it (closer), the unbroken run of
// paragraphs about the task, and a line introducing the role's list
// among them (intro), never the summary's first paragraph, which says
// what the job is, nor one about the client (roadmap 2026-0098, D1, D2 as
// revised, D4, D5). The closers stay, at the summary's end.
func rolesProseFromSummary(byKind map[sections.Kind][]entry) {
	role, sum := byKind[sections.Role], byKind[sections.Summary]
	if !listOnly(role) {
		return
	}
	first := slices.IndexFunc(sum, prose)
	if first < 0 {
		return
	}
	end := len(sum) // the run ends before end
	for end-1 > first && prose(sum[end-1]) && closer.MatchString(sum[end-1].text) && !task(sum[end-1]) && !intro.MatchString(sum[end-1].text) {
		end--
	}
	from := end
	for i := end - 1; i > first; i-- {
		if !task(sum[i]) && !(prose(sum[i]) && intro.MatchString(sum[i].text)) {
			break
		}
		from = i
	}
	if from == end || !slices.ContainsFunc(sum[from:end], task) {
		return
	}
	moved := slices.Clone(sum[from:end])
	for i := range moved {
		moved[i].sub = false
	}
	byKind[sections.Summary] = append(slices.Clone(sum[:from]), sum[end:]...)
	byKind[sections.Role] = append(moved, role...)
}

// summaryFromRole makes an ad with no summary one of its role's opening
// lines that frame the job: from the role's start, past headings left
// unsaid, the unbroken run of lines the framing cue marks, at most two,
// where the role has three lines of prose or more and keeps two (roadmap
// 2026-0100, D1, D2). It reports whether it did.
func summaryFromRole(byKind map[sections.Kind][]entry) bool {
	if slices.ContainsFunc(byKind[sections.Summary], func(e entry) bool { return e.text != "" }) {
		return false
	}
	role := byKind[sections.Role]
	n := 0
	for _, e := range role {
		if prose(e) {
			n++
		}
	}
	items := 0
	for _, e := range role {
		if e.item {
			items++
		}
	}
	// Plenty of role: three lines of prose, or a list of three tasks
	// or more, which is its account of the work (2026-0100, D2 as the
	// maintainer revised it, 2026-12-10).
	if n < 3 && items < 3 {
		return false
	}
	var take []int
	for i, e := range role {
		if e.heading && e.text == "" {
			continue // a heading left unsaid
		}
		if !prose(e) || e.sub || !frames(e.text) || endsColon(e.text) || len(take) == 2 {
			break
		}
		take = append(take, i)
	}
	if len(take) == 0 {
		// No line frames the job by its words: the summary is still
		// empty, so the role's first line of prose makes it, by its place
		// (the maintainer, 2026-12-10), unless it's a task, what's
		// required, a closer, a line introducing a list, or the
		// employer's pitch.
		for i, e := range role {
			if e.heading && e.text == "" {
				continue
			}
			t := strings.TrimSpace(e.text)
			if prose(e) && !e.sub && !task(e) && !duty.MatchString(t) && !endsColon(t) && !closer.MatchString(t) && !requiresCue.MatchString(t) && !grammars.Holds(grammars.CuePitch, t) {
				take = []int{i}
			}
			break
		}
	}
	if len(take) == 0 || n-len(take) < 2 && items < 3 {
		return false
	}
	var moved []entry
	for _, i := range take {
		moved = append(moved, role[i])
	}
	byKind[sections.Summary] = append(byKind[sections.Summary], moved...)
	var rest []entry
	for i, e := range role {
		if !slices.Contains(take, i) {
			rest = append(rest, e)
		}
	}
	byKind[sections.Role] = rest
	return true
}

// allSub reports whether all a role says is its responsibilities' part:
// each line said is of it, and there's one.
func allSub(es []entry) bool {
	said := false
	for _, e := range es {
		if e.text == "" {
			continue
		}
		if !e.sub {
			return false
		}
		said = true
	}
	return said
}

// benefitsFromSummary moves to the benefits a summary line that's the
// benefits by its label.
func benefitsFromSummary(byKind map[sections.Kind][]entry) {
	var keep, moved []entry
	es := byKind[sections.Summary]
	for i := 0; i < len(es); i++ {
		e := es[i]
		if prose(e) && benefitsLabel.MatchString(e.text) {
			moved = append(moved, e)
			// A label ending in a colon takes its list (the wash-up of
			// 2026-12-10).
			if endsColon(e.text) {
				for i+1 < len(es) && es[i+1].item {
					i++
					moved = append(moved, es[i])
				}
			}
			continue
		}
		keep = append(keep, e)
	}
	if len(moved) == 0 {
		return
	}
	byKind[sections.Summary] = keep
	byKind[sections.Benefits] = append(moved, byKind[sections.Benefits]...)
}

// trainingFromRole moves the role's prose that offers the employer's
// training or qualifications ("Our internal Learning and Development
// team also offer industry recognised apprenticeships…", "We'll provide
// the training, support and development you need…") to the end of the
// benefits, as a perk (roadmap 2026-0104). A line ending in a colon heads
// a list, and stays with it.
func trainingFromRole(byKind map[sections.Kind][]entry) {
	var keep, moved []entry
	for _, e := range byKind[sections.Role] {
		if prose(e) && trainingOffer.MatchString(e.text) && !endsColon(e.text) {
			moved = append(moved, e)
			continue
		}
		keep = append(keep, e)
	}
	if len(moved) == 0 {
		return
	}
	byKind[sections.Role] = keep
	byKind[sections.Benefits] = append(byKind[sections.Benefits], moved...) // a closer, after the list (the maintainer, 2026-12-10)
}

// trainingOffer matches a line that opens with the employer offering
// training: we, or our team or client, offering, providing or funding
// it. A line that opens on something else, the role or what's required,
// stays where it is, though a later sentence offers training.
var trainingOffer = regexp.MustCompile(`(?i)^\W*(?:in return,? |additionally,? |also,? )?(?:we|we'll|we will|our (?:[\w&]+ ){0,4}(?:team|client|company|business|organisation))\b(?: also)? (?:offer|provide|fund)s?\b[^.]{0,60}\b(?:apprenticeships?|qualifications?|training|courses?)\b`)

// saidOnce leaves out of the embedded chunks a sentence the ad has
// already said in them, of four words or more, keeping its first, as
// KINDS.md's boilerplate has "a line the ad says twice" (roadmap
// 2026-0096): the repeat goes to the boilerplate. The chunks are read in
// the order they're written, the summary first. A subheading and a line
// ending in a colon, which heads a list, are kept, and so are the items
// under it; a subheading left with nothing under it goes. It tidies the
// text first (see tidy) and leaves out a lone pay line a listed item
// repeats (see payOnce).
func saidOnce(texts map[sections.Kind][]string) {
	tidy(texts)
	payOnce(texts)
	order := []sections.Kind{sections.Summary, sections.Role, sections.Requirements, sections.Benefits}
	type at struct {
		k     sections.Kind
		i     int  // its line in keep[k]
		item  bool // a list item
		whole bool // the whole of its line
	}
	seen := map[string]at{}
	keep := map[sections.Kind][]string{}
	gone := map[sections.Kind]map[int]bool{}
	for _, k := range order {
		underColon := false // in the list a line ending in a colon introduces
		for _, l := range texts[k] {
			if subheadings[l] || endsColon(l) {
				keep[k] = append(keep[k], l)
				underColon = endsColon(l)
				continue
			}
			item := strings.HasPrefix(l, "- ")
			underColon = underColon && item
			if underColon {
				// Kept though said before: dropped, it would leave the
				// line introducing it alone (the wash-up of 2026-12-10).
				keep[k] = append(keep[k], l)
				continue
			}
			ss := sentences.Split(strings.TrimPrefix(l, "- "))
			var kept, dropped []string
			for _, sn := range ss {
				key := strings.Join(strings.FieldsFunc(strings.ToLower(sn), notLetterOrDigit), " ")
				first, said := seen[key]
				switch {
				case len(strings.Fields(key)) < 4 || !said:
					seen[key] = at{k, len(keep[k]), item, len(ss) == 1}
					kept = append(kept, sn)
				case item && len(ss) == 1 && !first.item && first.whole && first.k == k:
					// A list item among list items says it again: the item
					// is kept, and the line before it goes (the maintainer,
					// 2026-12-10).
					if gone[k] == nil {
						gone[k] = map[int]bool{}
					}
					gone[k][first.i] = true
					texts[chunk.Boilerplate] = append(texts[chunk.Boilerplate], keep[k][first.i])
					seen[key] = at{k, len(keep[k]), item, true}
					kept = append(kept, sn)
				default:
					dropped = append(dropped, sn)
				}
			}
			if len(dropped) > 0 {
				texts[chunk.Boilerplate] = append(texts[chunk.Boilerplate], strings.Join(dropped, " "))
			}
			if len(kept) == 0 {
				continue
			}
			t := strings.Join(kept, " ")
			if item {
				t = "- " + t
			}
			keep[k] = append(keep[k], t)
		}
	}
	for _, k := range order {
		var ls []string
		for i, l := range keep[k] {
			if !gone[k][i] {
				ls = append(ls, l)
			}
		}
		// A subheading with nothing under it, before the next or the end.
		var out []string
		for i, l := range ls {
			if subheadings[l] && (i+1 == len(ls) || subheadings[ls[i+1]]) {
				continue
			}
			out = append(out, l)
		}
		if len(out) == 0 {
			delete(texts, k)
			continue
		}
		texts[k] = out
	}
}

// notLetterOrDigit splits a sentence into its words for saidOnce's key,
// cheaper than a regexp (the wash-up of 2026-12-10).
func notLetterOrDigit(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }

// othersFromRoleAndSummary moves out of the role and the summary the
// lines a heading or an ad's opening left there of another kind, and
// the lists their introducing lines name (see othersFrom). Of the role:
// left there that are plainly of another kind: what the job requires
// ("We require a highly organised individual…", "Ideally you will be
// experienced…") to the end of the requirements, and a line introducing
// what the job offers ("In return…, you'll get:") with the list it
// introduces to the end of the benefits (the maintainer, 2026-12-10).
func othersFromRoleAndSummary(byKind map[sections.Kind][]entry) {
	othersFrom(byKind, sections.Role, 0)
	// The summary too, but for its first line, which says what the job
	// is (roadmap 2026-0099).
	othersFrom(byKind, sections.Summary, 1)
}

// othersFrom moves the requirements and a benefits list out of chunk k,
// from its line from on (see othersFromRoleAndSummary).
func othersFrom(byKind map[sections.Kind][]entry, k sections.Kind, from int) {
	es := byKind[k]
	var keep, reqs, bens, role []entry
	kept := 0 // lines of prose kept ahead of the moves: the first says what the job is
	for i := 0; i < len(es); i++ {
		e := es[i]
		if kept < from && !(prose(e) && endsColon(e.text)) {
			// The summary's first line of prose stays, but one introducing
			// a list, which moves with it if its list belongs elsewhere
			// (the wash-up of 2026-12-10).
			if prose(e) {
				kept++
			}
			keep = append(keep, e)
			continue
		}
		if prose(e) && endsColon(e.text) && i+1 < len(es) && es[i+1].item {
			// A line introducing a list, which says what the list is of:
			// the two move together, or stay (roadmap 2026-0099).
			to := introKind(e.text, k)
			if to != "" {
				block := []entry{e}
				for i+1 < len(es) && es[i+1].item && !es[i+1].heading {
					i++
					block = append(block, es[i])
				}
				switch to {
				case sections.Requirements:
					reqs = append(reqs, block...)
				case sections.Benefits:
					bens = append(bens, block...)
				case sections.Role:
					role = append(role, block...)
				}
				continue
			}
		}
		if prose(e) && !endsColon(e.text) && requiresCue.MatchString(e.text) {
			reqs = append(reqs, e)
			continue
		}
		keep = append(keep, e)
	}
	if len(reqs) == 0 && len(bens) == 0 && len(role) == 0 {
		return
	}
	byKind[k] = keep
	if len(reqs) > 0 {
		// Before the list, its introduction, so "Essential" and
		// "Desirable" stand; a bare list it lands in front of keeps the
		// "Essential" it would have had.
		rs := byKind[sections.Requirements]
		if listFirst(rs) && !slices.ContainsFunc(rs, func(e entry) bool { return e.text == "Essential" }) {
			reqs = append(reqs, entry{text: "Essential", heading: true})
		}
		byKind[sections.Requirements] = append(reqs, rs...)
	}
	byKind[sections.Benefits] = append(byKind[sections.Benefits], bens...)
	byKind[sections.Role] = append(byKind[sections.Role], role...)
}

// introKind returns the chunk a line introducing a list in chunk k says
// the list belongs to, or "" if it doesn't say, or says k: what's
// offered plainly ("In return…"), then what's required ("To be
// considered…, you will have:"), then a benefits word, then, from the
// summary, the duties.
func introKind(t string, k sections.Kind) sections.Kind {
	var to sections.Kind
	switch {
	case offersIntro.MatchString(t):
		to = sections.Benefits // "In return…, we're offering…" before what's required
	case reqIntro.MatchString(t):
		to = sections.Requirements
	case benefitsIntro.MatchString(t):
		to = sections.Benefits
	case k == sections.Summary && dutiesIntro.MatchString(t):
		to = sections.Role
	}
	if to == k {
		return ""
	}
	return to
}

var (
	reqIntro      = regexp.MustCompile(`(?i)\bto be considered\b|\byou (?:must|should) (?:have|hold|possess)\b|\byou(?:'ll| will) (?:need|require)\b|\bneed to succeed\b|^\W*(?:(?:key|essential|desirable|required|relevant) )?(?:experience|skills?|qualifications?|requirements?|criteria)\b[^:.]{0,80}:\s*$|\bwe(?:'d| would) prefer candidates\b|\bparticularly interested in\b[^:]{0,60}\bwith\b|\bthe (?:ideal|successful) (?:[\w-]+ ){0,3}(?:will|must|should) (?:have|be)\b`)
	benefitsIntro = regexp.MustCompile(`(?i)\breward\w* (?:you|your)\b|\bbenefits\b|\bperks\b|\bwhat you(?:'ll| will) get\b`)
	dutiesIntro   = regexp.MustCompile(`(?i)\b(?:responsibilities|duties|tasks)\b|\bday[- ]to[- ]day\b|\bthe role (?:will )?(?:involves?|includes?)\b|\bwill (?:involve|include)\b|\byou(?:'ll| will) be responsible for\b|\bactivities such as\b`)
)

var (
	// offersIntro matches a line introducing what the job offers.
	offersIntro = regexp.MustCompile(`(?i)\bin return\b|\bwe(?:'re| are) offering\b|\byou(?:'ll| will) (?:get|receive|enjoy|be rewarded)\b|\bwe (?:can |will |'ll )?offer\b|\bbenefits (?:include|are)\b|\bwhat we offer\b`)
	// requiresCue matches a line opening with what the job requires.
	requiresCue = regexp.MustCompile(`(?i)^\W*(?:we (?:require|need|seek) (?:a|an|someone)\b|ideally,? you (?:will|'ll|should|would) (?:be|have)\b|you (?:must|should) (?:have|hold|possess)\b|you will (?:need|hold|possess)\b|you will have (?:a |an )?(?:proven|previous|prior|strong|good|excellent|solid|demonstrable|relevant|significant|extensive|experience|knowledge|qualifications?|(?:a )?(?:degree|full|valid|clean))\b|the (?:ideal|successful) (?:[\w-]+ ){0,3}(?:will|must|should) (?:have|possess|hold|be (?:a|an|able|experienced|qualified|someone|confident|comfortable))\b)`)
)

// advertisersOwnLines moves to the boilerplate the lines of the embedded
// chunks that are the advertiser's own, not the job's (roadmap 2026-0103;
// the maintainer, 2026-12-10): a heading naming only the advertiser ("Why
// [Agency]?"), with its account of itself after it; the employer's awards
// and rankings; a line only naming the role ("The HGV Technician Role");
// and a heading of its vision, mission or values with its motto. A line
// ending in a colon takes the list it introduces with it.
func advertisersOwnLines(byKind map[sections.Kind][]entry) {
	for _, k := range []sections.Kind{sections.Summary, sections.Role, sections.Requirements, sections.Benefits} {
		es := byKind[k]
		var keep, out []entry
		for i := 0; i < len(es); i++ {
			e := es[i]
			switch {
			case e.advertiser:
				// A section's heading naming only the advertiser, left
				// unsaid: its lines' kinds are their own, but for a
				// strapline of a few words straight after it ("Making
				// Recruitment Personal.").
				out = append(out, e)
				if k != sections.Benefits && i+1 < len(es) && prose(es[i+1]) && len(strings.Fields(es[i+1].text)) <= 5 && !grammars.Holds(grammars.CueOffered, es[i+1].text) {
					i++
					out = append(out, es[i])
				}
			case (prose(e) || e.heading) && e.text != "" && len(strings.Fields(e.text)) <= 8 && aboutAdvertiser(e.text):
				out = append(out, e)
				if j := withList(es, i); j > i {
					out, i = append(out, es[i+1:j+1]...), j
					continue
				}
				// The advertiser's account of itself after it, not what
				// it offers, which the benefits keep.
				for k != sections.Benefits && i+1 < len(es) && prose(es[i+1]) && ofItself(es[i+1].text) {
					i++
					out = append(out, es[i])
				}
			case prose(e) && employersAward.MatchString(e.text) && !awardOfTheJob.MatchString(e.text):
				// The employer's awards and rankings: its pitch (the
				// maintainer, 2026-12-10).
				out = append(out, e)
			case (prose(e) || e.heading) && kindLine.MatchString(strings.TrimSpace(e.text)) && !sentence.MatchString(e.text):
				// "The HGV Technician Role": a heading of the role in a
				// line of its own, said by the chunk's kind (the
				// maintainer, 2026-12-10).
				out = append(out, e)
			case (prose(e) || e.heading) && motto.MatchString(e.text):
				out = append(out, e)
				if j := withList(es, i); j > i {
					out, i = append(out, es[i+1:j+1]...), j
					continue
				}
				if i+1 < len(es) && prose(es[i+1]) && (quoted(es[i+1].text) || grammars.Holds(grammars.CuePitch, es[i+1].text)) {
					i++
					out = append(out, es[i])
				}
			default:
				keep = append(keep, e)
			}
		}
		if len(out) == 0 {
			continue
		}
		byKind[k] = keep
		byKind[chunk.Boilerplate] = append(byKind[chunk.Boilerplate], out...)
	}
}

// withList returns the index of the last of the list items after es[i],
// if es[i] ends in a colon, so a line moved takes the list it introduces
// (the wash-up of 2026-12-10); else i.
func withList(es []entry, i int) int {
	if !endsColon(es[i].text) {
		return i
	}
	for i+1 < len(es) && es[i+1].item {
		i++
	}
	return i
}

// endsColon reports whether a line ends in a colon, introducing what
// follows it.
func endsColon(t string) bool { return strings.HasSuffix(strings.TrimSpace(t), ":") }

var (
	// employersAward matches an employer's award or ranking: "awarded a
	// three-star rating…, ranked 9th in the top 20…", "Recognised as a Top
	// Employer", "named among the Top 100".
	employersAward = regexp.MustCompile(`(?i)\b(?:awarded|ranked|voted|named|recogni[sz]ed)\b[^.]{0,80}\b(?:best (?:big )?(?:companies|company|places|employers?|workplaces)|top (?:\d+|employers?)\b|great place to work|employer of the year|inspiring workplaces|investors in people|iip\b)`)
	// awardOfTheJob matches what keeps an award line the job's: it frames
	// the opportunity, or it's the setting's, a school's rating.
	awardOfTheJob = regexp.MustCompile(`(?i)\bopportunity\b|\bschool\b|\bofsted\b|\bpupils?\b|\bnursery\b`)
)

// kindLine matches a line that only names the job's role: "The HGV
// Technician Role", "Your Role", "About the Position:".
var kindLine = regexp.MustCompile(`(?i)^(?:about )?(?:the|your|this|our) (?:[\w&/'.+-]+ ){0,5}(?:role|position|opportunity|vacancy|job)$`) // never a line ending in a colon, which introduces what follows

// sentence matches a line that says something of the role, not only
// names it: "This is not a standard complaints role".
var sentence = regexp.MustCompile(`(?i)\b(?:is|are|was|will|would|can|has|have)\b`)

// motto matches a heading of the employer's vision, mission, values,
// purpose or ethos.
var motto = regexp.MustCompile(`(?i)^\W*(?:our )?(?:vision|mission|values|purpose|ethos)(?: (?:&|and) (?:vision|mission|values|purpose|ethos))*\W*$`)

// quoted reports whether a line is a quotation.
func quoted(t string) bool {
	t = strings.TrimSpace(t)
	return strings.HasPrefix(t, "\"") || strings.HasPrefix(t, "“")
}

// ofItself reports whether a line after a heading naming the advertiser
// is its account of itself: its pitch, or the recruiter saying what it
// is, or a strapline of a few words, and not something offered.
func ofItself(t string) bool {
	if grammars.Holds(grammars.CueOffered, t) || offersIntro.MatchString(t) {
		return false
	}
	return len(strings.Fields(t)) <= 5 || grammars.Holds(grammars.CuePitch, t) || grammars.Holds(grammars.CueRecruiterItself, t) || grammars.Holds(grammars.CueSpeaksOfItself, t)
}

// frames reports whether a line frames the job in any of its sentences:
// "At [Employer], we pride ourselves on… To help us…, we're looking for
// dedicated Venue Cleaners to join our team." (the maintainer, on ad
// 225682780, 2026-12-10).
func frames(t string) bool {
	for _, sn := range sentences.Split(t) {
		if framingCue.MatchString(strings.TrimSpace(sn)) || framingLater.MatchString(sn) {
			return true
		}
	}
	return false
}

// framingLater matches the framing at the end of a sentence's opening
// clause: "To help us maintain…, we're looking for…".
var framingLater = regexp.MustCompile(`(?i)^[^.]{0,120}, we(?:'re| are) (?:currently )?(?:looking for|seeking|recruiting|hiring)\b`)

// duty matches a line of the role that's a task, by its opening: "You'll
// help pupils manage emotions…", "You will set the technical direction…".
var duty = regexp.MustCompile(`(?i)^\W*(?:you(?:'ll| will)|your (?:role|duties|day|responsibilities))\b`)

// payOnce leaves out of the benefits a lone line of pay ("Salary:
// £45,000-£50,000 per annum") whose figures a list item there gives too
// ("- £45,000-£50,000 per annum, depending on experience"), where the
// benefits are mostly list items: the item is kept (the maintainer,
// 2026-12-10). The figures stay facts of the details.
func payOnce(texts map[sections.Kind][]string) {
	ls := texts[sections.Benefits]
	items := 0
	for _, l := range ls {
		if strings.HasPrefix(l, "- ") {
			items++
		}
	}
	if items*2 <= len(ls) {
		return
	}
	var keep []string
	for _, l := range ls {
		if !strings.HasPrefix(l, "- ") {
			if fs := money.FindAllString(l, -1); len(fs) > 0 && slices.ContainsFunc(ls, func(o string) bool {
				return strings.HasPrefix(o, "- ") && hasAll(o, fs)
			}) {
				texts[chunk.Boilerplate] = append(texts[chunk.Boilerplate], l)
				continue
			}
		}
		keep = append(keep, l)
	}
	texts[sections.Benefits] = keep
}

// hasAll reports whether t holds every one of the figures fs.
func hasAll(t string, fs []string) bool {
	got := money.FindAllString(t, -1)
	for _, f := range fs {
		if !slices.Contains(got, f) {
			return false
		}
	}
	return true
}

var money = regexp.MustCompile(`[£€$]\s?\d[\d,.]*k?`)

// tidy writes the maintainer's spot checks of 2026-12-10 into the
// embedded chunks' text: a line that only introduces the requirements
// ("What you'll need to succeed:") is their "Essential"; a bare label
// over more of the requirements' list ("Personal Attributes") is left
// out; and a list item ending in a colon over a lettered or numbered
// list ("a) Achieves business results…") is outdented as prose, the
// lines after it a list of their own.
func tidy(texts map[sections.Kind][]string) {
	if rs := texts[sections.Requirements]; len(rs) > 0 && !slices.Contains(rs, "Essential") && reqsOnly.MatchString(rs[0]) {
		texts[chunk.Boilerplate] = append(texts[chunk.Boilerplate], rs[0])
		rs[0] = "Essential"
	}
	if rs := texts[sections.Requirements]; len(rs) > 0 {
		var keep []string
		for i, l := range rs {
			if i > 0 && i+1 < len(rs) && strings.HasPrefix(rs[i+1], "- ") && reqLabel.MatchString(l) {
				texts[chunk.Boilerplate] = append(texts[chunk.Boilerplate], l)
				continue
			}
			keep = append(keep, l)
		}
		texts[sections.Requirements] = keep
	}
	for _, k := range []sections.Kind{sections.Summary, sections.Role, sections.Requirements, sections.Benefits} {
		ls := texts[k]
		for i := 0; i+1 < len(ls); i++ {
			if !strings.HasPrefix(ls[i], "- ") || !endsColon(ls[i]) || !lettered.MatchString(ls[i+1]) {
				continue
			}
			ls[i] = strings.TrimPrefix(ls[i], "- ")
			for j := i + 1; j < len(ls) && lettered.MatchString(ls[j]); j++ {
				ls[j] = "- " + lettered.ReplaceAllString(ls[j], "")
			}
		}
	}
}

var (
	// reqsOnly matches a line that only introduces the requirements.
	reqsOnly = regexp.MustCompile(`(?i)^\W*(?:what (?:you(?:'ll| will) need|we(?:'re| are) looking for|we need)(?: (?:to succeed|from you|in you))?|you(?:'ll| will) need|requirements|essential (?:criteria|requirements|skills)|the essentials|about you|who you are|key requirements)\W*$`)
	// reqLabel matches a bare label of a kind of requirement.
	reqLabel = regexp.MustCompile(`(?i)^\W*(?:(?:key|personal|essential|technical|core|professional) )?(?:attributes|skills|experience|qualifications|knowledge|competencies|abilities|qualities|requirements|skills (?:&|and) (?:experience|qualifications|knowledge|attributes))\W*$`)
	// lettered matches a line numbered or lettered as a list: "a) ",
	// "1. ", "(ii) ".
	lettered = regexp.MustCompile(`^\(?(?:[a-z]|\d{1,2}|[ivx]{1,4})[).]\s+`)
)
