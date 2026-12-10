package sieve

import (
	"regexp"
	"slices"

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
	framingCue = regexp.MustCompile(`(?i)^(?:this is an? |this (?:role|position|job|post|vacancy) is |as an? [^,.]{2,80}? (?:at|with|for|in|within) [^,.]{2,80}?, you(?:'ll| will) |we are (?:currently )?(?:looking for|seeking|recruiting|hiring)\b|we're (?:currently )?(?:looking for|seeking|recruiting|hiring)\b|we have an? (?:exciting |fantastic |great |new )?(?:opportunity|vacancy|opening)\b|an? (?:exciting |fantastic |great |new )?(?:opportunity|vacancy) (?:has arisen|is available|exists)\b|[A-Z][\w&'.-]*(?: [A-Z][\w&'.-]*){0,5} (?:is|are) (?:currently )?(?:looking for|seeking|recruiting|hiring)\b|(?:the|our) (?:business|company|client|organisation|organization|firm|practice|group|consultancy|school|trust|charity|home|hospital|team) (?:is|are|has|have|delivers|provides|specialises|specializes|operates|offers|was|works|employs)\b)`)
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
	if n < 3 {
		return false
	}
	var take []int
	for i, e := range role {
		if e.heading && e.text == "" {
			continue // a heading left unsaid
		}
		if !prose(e) || e.sub || !framingCue.MatchString(e.text) || len(take) == 2 {
			break
		}
		take = append(take, i)
	}
	if len(take) == 0 || n-len(take) < 2 {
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
	for _, e := range byKind[sections.Summary] {
		if prose(e) && benefitsLabel.MatchString(e.text) {
			moved = append(moved, e)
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
