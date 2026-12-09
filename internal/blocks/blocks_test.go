package blocks

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// show writes blocks as one line each, for comparing: the kind, the text,
// and any cues; a list's items follow it, indented.
func show(blocks []Block) []string {
	var out []string
	item := func(prefix string, it Item) string {
		s := fmt.Sprintf("%s%q", prefix, it.Text)
		if it.Cues.Heading {
			s += " heading"
		}
		if it.Cues.Bold {
			s += " bold"
		}
		if it.Cues.Italic {
			s += " italic"
		}
		if it.Cues.BoldLead != "" {
			s += fmt.Sprintf(" lead=%q", it.Cues.BoldLead)
		}
		if it.Cues.Added != "" {
			s += fmt.Sprintf(" added=%q", it.Cues.Added)
		}
		if it.Cues.Gap {
			s += " gap"
		}
		return s
	}
	for _, b := range blocks {
		if b.Kind == List {
			out = append(out, "list")
			for _, it := range b.Items {
				out = append(out, item("  ", it))
			}
			continue
		}
		out = append(out, item(b.Kind.String()+" ", Item{Text: b.Text, Cues: b.Cues}))
	}
	return out
}

func TestSplit(t *testing.T) {
	tests := []struct {
		name string
		html string
		want []string
	}{
		// Bars run a list along a line (roadmap 2026-0025): three or more
		// short items are a list's, after the ad's header; two, or a long
		// one, or in the header, the line stays whole.
		{
			"a list run along a line between bars",
			`<p>We are hiring a driver for our depot in Leeds today.</p><p>Company Van | Fuel Card | Paid Overtime | Excellent Benefits</p>`,
			[]string{`paragraph "We are hiring a driver for our depot in Leeds today."`, "list", `  "Company Van"`, `  "Fuel Card"`, `  "Paid Overtime"`, `  "Excellent Benefits"`},
		},
		{
			"bars in the header, two items, or a long item",
			`<p>Uxbridge | Permanent | Full-time</p><p>We are hiring a driver for our depot in Leeds today.</p><p>Full Time | 40 Hours Per Week</p><p>Contract role for a minimum of 6 months | likely extended | could become permanent</p>`,
			[]string{`paragraph "Uxbridge | Permanent | Full-time"`, `paragraph "We are hiring a driver for our depot in Leeds today."`, `paragraph "Full Time | 40 Hours Per Week"`, `paragraph "Contract role for a minimum of 6 months | likely extended | could become permanent"`},
		},
		{
			"a list run along a line between bullets",
			`<p>We are hiring a driver for our depot in Leeds today.</p><p>Free parking • Pension • 25 days' holiday</p><p>• A van</p>`,
			[]string{`paragraph "We are hiring a driver for our depot in Leeds today."`, "list", `  "Free parking"`, `  "Pension"`, `  "25 days' holiday"`, `paragraph "A van"`},
		},
		{
			"a bold lead over bars stays its line's, for the headings",
			`<p>We are hiring a driver for our depot in Leeds today.</p><p><strong>Benefits:</strong> Company Van | Fuel Card | Paid Overtime</p>`,
			[]string{`paragraph "We are hiring a driver for our depot in Leeds today."`, `paragraph "Benefits: Company Van | Fuel Card | Paid Overtime" lead="Benefits:"`},
		},
		{
			"a bold first item over bars is a list's still",
			`<p>We are hiring a driver for our depot in Leeds today.</p><p><strong>Manufacturer Training</strong> | Overtime Available | Career Progression</p>`,
			[]string{`paragraph "We are hiring a driver for our depot in Leeds today."`, "list", `  "Manufacturer Training"`, `  "Overtime Available"`, `  "Career Progression"`},
		},
		{
			"bars with no space about them aren't a list's",
			`<p>We are hiring a driver for our depot in Leeds today.</p><p>Use A|B|C syntax in the shell</p>`,
			[]string{`paragraph "We are hiring a driver for our depot in Leeds today."`, `paragraph "Use A|B|C syntax in the shell"`},
		},
		{
			"a list's item run along with bars",
			`<p>We are hiring a driver for our depot in Leeds today.</p><ul><li>Pension</li><li>Company Van | Fuel Card | Phone</li></ul>`,
			[]string{`paragraph "We are hiring a driver for our depot in Leeds today."`, "list", `  "Pension"`, `  "Company Van"`, `  "Fuel Card"`, `  "Phone"`},
		},
		{
			"a bold heading, then text",
			`<p><strong>The role</strong></p><p>We build things.</p>`,
			[]string{`paragraph "The role" bold`, `paragraph "We build things."`},
		},
		{
			"a field with a bold label",
			`<p><strong>Salary:</strong> £30,000</p>`,
			[]string{`paragraph "Salary: £30,000" lead="Salary:"`},
		},
		{
			"fields on lines split by <br>",
			`<p><strong>Hours:</strong> 40<br><strong>Contract:</strong> Permanent</p>`,
			[]string{`line "Hours: 40" lead="Hours:"`, `line "Contract: Permanent" lead="Contract:"`},
		},
		{
			"a heading and its text in one paragraph",
			`<p><strong>The role</strong><br>We build things.</p>`,
			[]string{`line "The role" bold`, `line "We build things."`},
		},
		{
			"a trailing <br> leaves one paragraph",
			`<p>Text<br></p><p><br>More</p>`,
			[]string{`paragraph "Text"`, `paragraph "More"`},
		},
		{
			"spacers are dropped",
			"<p> </p><p>&nbsp;</p><p><strong> </strong></p><p>\u200b</p><p><br></p>",
			nil,
		},
		{
			"a list, with a paragraph inside an item",
			`<ul><li>Drive</li><li><p>Deliver</p></li></ul>`,
			[]string{"list", `  "Drive"`, `  "Deliver"`},
		},
		{
			"text before bare items, and after them at the end",
			`Intro<li>One</li>Outro`,
			[]string{`paragraph "Intro"`, "list", `  "One"`, `paragraph "Outro"`},
		},
		{
			"bare items make a list, ended by what follows",
			`<li>One</li><li>Two</li><p>After</p>`,
			[]string{"list", `  "One"`, `  "Two"`, `paragraph "After"`},
		},
		{
			"a sublist joins its list",
			`<ul><li>Shifts<ul><li>Days</li><li>Nights</li></ul></li><li>Pay</li></ul>`,
			[]string{"list", `  "Shifts"`, `  "Days"`, `  "Nights"`, `  "Pay"`},
		},
		{
			"items whose </li> is left out",
			`<ul><li>One<li>Two</ul>`,
			[]string{"list", `  "One"`, `  "Two"`},
		},
		{
			"a <br> after an item's text ends the item, even where what follows is part of it",
			`<ul><li>Days<br>Nights</li></ul>`,
			[]string{"list", `  "Days"`, `paragraph "Nights"`},
		},
		{
			"a bold item",
			`<ul><li><strong>Benefits</strong></li><li>Pension</li></ul>`,
			[]string{"list", `  "Benefits" bold`, `  "Pension"`},
		},
		{
			"text outside any tag, between blocks",
			`<p>Intro</p>Loose text<ul><li>Item</li></ul>`,
			[]string{`paragraph "Intro"`, `paragraph "Loose text"`, "list", `  "Item"`},
		},
		{
			"a heading tag",
			`<h3>About <em>us</em></h3><p>We care.</p>`,
			[]string{`paragraph "About us" heading`, `paragraph "We care."`},
		},
		{
			"entities decoded, white space collapsed, the no-break space made plain",
			"<p>Fish &amp; chips\n\t  for &pound;5&nbsp;each &lt;p&gt;</p>",
			[]string{`paragraph "Fish & chips for £5 each <p>"`},
		},
		{
			"script and style dropped",
			`<style>p{}</style><p>Text<script>x()</script></p>`,
			[]string{`paragraph "Text"`},
		},
		{
			// Text is cleaned (see internal/clean): an emoji bullet goes,
			// and with it the bold lead it was.
			"an emoji bullet in bold",
			`<p><strong>✏️ </strong>Enjoy flexibility.</p>`,
			[]string{`paragraph "Enjoy flexibility."`},
		},
		{
			"a label symbol becomes its English label",
			`<p>📍 Leeds</p><p><b>💷 </b>£30,000 a year</p><ul><li>✅ Long term work</li></ul>`,
			[]string{`paragraph "Location: Leeds" added="Location: "`, `paragraph "Pay: £30,000 a year" added="Pay: "`,
				"list", `  "Long term work"`},
		},
		{
			// Lines that open with the same symbol, not closing with it,
			// are a list; a lone one, or ones that differ, aren't.
			"lines opening with the same symbol are a list",
			`<p>✅ Weekly pay<br>✅ Free parking<br>✔️ Training</p><p>📢 Hiring now 📢</p><p>📢 Apply today</p>`,
			[]string{"list", `  "Weekly pay"`, `  "Free parking"`, `line "Training"`,
				`paragraph "Hiring now"`, `paragraph "Apply today"`},
		},
		{
			"lines opening with an asterisk or a dash are a list",
			`<p>*Servicing<br>*Home based</p><p>- Full-time</p><p>- Long term</p>`,
			[]string{"list", `  "Servicing"`, `  "Home based"`, "list", `  "Full-time"`, `  "Long term"`},
		},
		{
			"paragraphs opening with the same symbol are a list too",
			`<p>✨ One</p><p>✨ Two</p><p>Then text.</p>`,
			[]string{"list", `  "One"`, `  "Two"`, `paragraph "Then text."`},
		},
		{
			// All in bold, it's a heading's, and takes no label.
			"a bold line opening with a label symbol keeps no label",
			`<p><strong>💷 What We Offer</strong></p><p><b>📍 The Role</b></p>`,
			[]string{`paragraph "What We Offer" bold`, `paragraph "The Role" bold`},
		},
		{
			"typographic punctuation made plain",
			`<p>“Quoted” – text…</p>`,
			[]string{`paragraph "\"Quoted\" - text..."`},
		},
		{
			"bold later in the text is no cue",
			`<p>Pay is <b>great</b></p>`,
			[]string{`paragraph "Pay is great"`},
		},
		{
			"bold split across tags is still all bold",
			`<p><strong>What you'll</strong> <b>be doing</b></p>`,
			[]string{`paragraph "What you'll be doing" bold`},
		},
		{
			"plain text: a newline ends a line, a blank line a block",
			`The role
We build things.

Benefits:
- Pension

`,
			[]string{`line "The role"`, `line "We build things."`, `line "Benefits:" gap`, `line "Pension"`},
		},
		{
			"plain text: one line on its own is a paragraph",
			`Driver needed.

Apply now.`,
			[]string{`paragraph "Driver needed."`, `paragraph "Apply now." gap`},
		},
		{
			"plain text keeps inline tags' cues, across newlines",
			`<b>Salary:</b> £30,000
<b>The role</b>
Drive.`,
			[]string{`line "Salary: £30,000" lead="Salary:"`, `line "The role" bold`, `line "Drive."`},
		},
		{
			"plain text with CRLF line ends",
			"One\r\nTwo\r\n\r\nThree",
			[]string{`line "One"`, `line "Two"`, `paragraph "Three" gap`},
		},
		{
			"a wall of text stays one paragraph",
			`We're hiring.What you'll be doingYou'll lead a team.How to applyEmail us.`,
			[]string{`paragraph "We're hiring.What you'll be doingYou'll lead a team.How to applyEmail us."`},
		},
		{
			"in HTML, newlines are only spacing",
			`<ul>
 <li>
 <p>Drive</p>
 </li>
</ul>
<p>Apply
now.</p>`,
			[]string{"list", `  "Drive"`, `paragraph "Apply now."`},
		},
		{
			"in HTML, bare lines between tags keep their newlines",
			`<p>We're hiring.</p>Key Responsibilities
HR Administration
<ul><li>Payroll</li></ul>`,
			[]string{`paragraph "We're hiring."`, `line "Key Responsibilities"`, `line "HR Administration"`, "list",
				`  "Payroll"`},
		},
		{
			"in HTML, a blank line between bare lines ends a block",
			`<p>Leeds</p>We're hiring
a driver.

The Role
You'll drive.`,
			[]string{`paragraph "Leeds"`, `paragraph "We're hiring a driver."`, `line "The Role" gap`,
				`line "You'll drive."`},
		},
		{
			"in HTML, a newline after a word that can't end a line is wrapping, before a capital too",
			`<p><strong>A Different Kind of Role: Welcome to
Northern Repairs</strong></p>Days: Weekdays and
Saturdays, Sales &
Marketing`,
			[]string{`paragraph "A Different Kind of Role: Welcome to Northern Repairs" bold`,
				`paragraph "Days: Weekdays and Saturdays, Sales & Marketing"`},
		},
		{
			"in HTML laid out with a tag on each line, a newline beside a tag is only spacing",
			`<p>
 <strong>
  Location:
 </strong>
 Hampshire
 <br>
 <strong>Salary:</strong>
 £30,000
</p>
<strong>We</strong>
 are hiring a
<strong>
 Damage Assessor
</strong>
. Apply now.`,
			[]string{`line "Location: Hampshire" lead="Location:"`, `line "Salary: £30,000" lead="Salary:"`,
				`paragraph "We are hiring a Damage Assessor . Apply now." lead="We"`},
		},
		{
			"a plain-text ad with a tagged footer keeps its newlines",
			`About the Role
We need teachers.

Responsibilities
- Teach
- Mark
<p>Footer one.<br>Footer two.</p>`,
			[]string{`line "About the Role"`, `line "We need teachers."`, `line "Responsibilities" gap`, "list",
				`  "Teach"`, `  "Mark"`, `line "Footer one."`, `line "Footer two."`},
		},
		{
			"a blank line from <br><br> marks the line after it",
			`<p>Benefits:<br>Pension<br><br>How to apply<br>&nbsp;<br>Email us<br></p><p>Thanks</p>`,
			[]string{`line "Benefits:"`, `line "Pension"`, `line "How to apply" gap`, `line "Email us" gap`,
				`paragraph "Thanks"`},
		},
		{
			"blank lines between paragraphs mark the paragraph after them",
			`<p>One</p><br><br><p>Two</p><p>Three<br><br></p><p>Four</p>`,
			[]string{`paragraph "One"`, `paragraph "Two" gap`, `paragraph "Three"`, `paragraph "Four" gap`},
		},
		{
			"stray end tags change nothing",
			`</strong></ul></li><p>Text</p>`,
			[]string{`paragraph "Text"`},
		},
		{
			"a stray </li> or </ul> after text makes no list",
			`Intro</li><p>More</p>Outro</ul>`,
			[]string{`paragraph "Intro"`, `paragraph "More"`, `paragraph "Outro"`},
		},
		{
			"an item's own paragraph after its sublist, in the ad's order",
			`<ul><li>Shifts<ul><li>Days</li></ul><p>Rota to follow</p></li><li>Pay</li></ul>`,
			[]string{"list", `  "Shifts"`, `  "Days"`, `paragraph "Rota to follow"`, "list", `  "Pay"`},
		},
		{
			"the whole ad in one item, headings and all, in the ad's order",
			`<ul><li><ul><li>£30,000</li></ul><p>Intro</p><p><strong>Benefits</strong></p><ul><li>Leave</li></ul>` +
				`<p><strong>Why us?</strong></p><p>Pitch</p></li></ul>`,
			[]string{"list", `  "£30,000"`, `paragraph "Intro"`, `paragraph "Benefits" bold`, "list", `  "Leave"`,
				`paragraph "Why us?" bold`, `paragraph "Pitch"`},
		},
		{
			"text between an item's sublists is a block of its own, in the ad's order",
			`<ul><li><ul><li>Duties</li></ul> <br><strong>You will have:</strong> <br><ul><li>Experience</li></ul>` +
				`<strong>And:</strong><ul><li>Licence</li></ul></li></ul>`,
			[]string{"list", `  "Duties"`, `paragraph "You will have:" bold`, "list", `  "Experience"`,
				`paragraph "And:" bold`, "list", `  "Licence"`},
		},
		{
			"text after a <br> in an item leaves it, each line a block, in the ad's order",
			`<ul><li>Drive safely<br>Skills and Experience<br>Essential</li><li>Lift</li></ul>`,
			[]string{"list", `  "Drive safely"`, `line "Skills and Experience"`, `line "Essential"`, "list",
				`  "Lift"`},
		},
		{
			"paragraphs after an item's text leave it",
			`<ul><li>One</li><li>Two<p>Next heading</p><p>More text.</p></li><li>Three</li></ul>`,
			[]string{"list", `  "One"`, `  "Two"`, `paragraph "Next heading"`, `paragraph "More text."`, "list",
				`  "Three"`},
		},
		{
			"an item's text in its own <p>, or with a <br> after it, stays one item",
			`<ul><li><p>Drive</p></li><li>Lift<br></li><li> <p>Carry</p> </li></ul>`,
			[]string{"list", `  "Drive"`, `  "Lift"`, `  "Carry"`},
		},
		{
			"a list never closed doesn't swallow what follows it",
			`<ul><li>One<li>Two<p>After the list.<p>More text.`,
			[]string{"list", `  "One"`, `  "Two"`, `paragraph "After the list."`, `paragraph "More text."`},
		},
		{
			"a heading tag after an item's text leaves it, as a <p> does",
			`<ul><li>Intro <h3>Head</h3> more</li></ul>`,
			[]string{"list", `  "Intro"`, `paragraph "Head" heading`, `paragraph "more"`},
		},
		{
			"a heading tag never closed ends at the next block, keeping its cue",
			`<h3>Heading<p>Text under it.<br>Its second line.<p>More text.`,
			[]string{`paragraph "Heading" heading`, `line "Text under it."`, `line "Its second line."`,
				`paragraph "More text."`},
		},
		{
			"bold opened in a paragraph ends with it, closed or not",
			`<p><b>Heading<p>Text under it.</p><p><strong>Notice</p><p>Footer</p>`,
			[]string{`paragraph "Heading" bold`, `paragraph "Text under it."`, `paragraph "Notice" bold`,
				`paragraph "Footer"`},
		},
		{
			"italic in <em> or <i>, all of it or part",
			`<p><em>The role</em></p><p><i>Note</i></p><p>We build <em>things</em>.</p><ul><li><i>Pension</i></li></ul>`,
			[]string{`paragraph "The role" italic`, `paragraph "Note" italic`, `paragraph "We build things."`,
				"list", `  "Pension" italic`},
		},
		{
			"bold and italic together",
			`<p><strong><em>Benefits</em></strong></p><p><b>Salary</b> <i>negotiable</i></p>`,
			[]string{`paragraph "Benefits" bold italic`, `paragraph "Salary negotiable" lead="Salary"`},
		},
		{
			"italic opened in a paragraph ends with it, closed or not",
			`<p><em>Heading<p>Text under it.</p><p><i>Notice</p><p>Footer</p>`,
			[]string{`paragraph "Heading" italic`, `paragraph "Text under it."`, `paragraph "Notice" italic`,
				`paragraph "Footer"`},
		},
		{
			"italic around paragraphs stays on each",
			`<em><p>One</p><p>Two</p></em><p>Three</p>`,
			[]string{`paragraph "One" italic`, `paragraph "Two" italic`, `paragraph "Three"`},
		},
		{
			"bold around paragraphs stays on each",
			`<strong><p>One</p><p>Two</p></strong><p>Three</p>`,
			[]string{`paragraph "One" bold`, `paragraph "Two" bold`, `paragraph "Three"`},
		},
		{
			"a heading tag left open ends with the block around it",
			"<div><h3>Benefits</div>Holiday pay\nPension<p>Next</p>",
			[]string{`paragraph "Benefits" heading`, `line "Holiday pay"`, `line "Pension"`, `paragraph "Next"`},
		},
		{
			"blank lines before all of a plain-text ad are no gap",
			"\n\nHello\n\nThere",
			[]string{`paragraph "Hello"`, `paragraph "There" gap`},
		},
		{
			"HTML's other block-level tags end blocks too",
			`<section>First<aside>Second</aside><center>Third</center><figure>Fourth<figcaption>Fifth</figcaption></figure>`,
			[]string{`paragraph "First"`, `paragraph "Second"`, `paragraph "Third"`, `paragraph "Fourth"`,
				`paragraph "Fifth"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := show(Split(tt.html))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Split(%q)\n got: %q\nwant: %q", tt.html, got, tt.want)
			}
		})
	}
}

func TestJSON(t *testing.T) {
	blocks := Split(`<p><strong>Hours:</strong> 40<br>Mon-Fri</p><ul><li>Pension</li></ul>`)
	data, err := json.Marshal(blocks)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"kind":"line","text":"Hours: 40","cues":{"bold_lead":"Hours:"}},` +
		`{"kind":"line","text":"Mon-Fri"},` +
		`{"kind":"list","items":[{"text":"Pension"}]}]`
	if string(data) != want {
		t.Errorf("\n got: %s\nwant: %s", data, want)
	}
}

func TestKindString(t *testing.T) {
	for k, want := range map[Kind]string{Paragraph: "paragraph", Line: "line", List: "list", 7: "unknown", -1: "unknown"} {
		if got := k.String(); got != want {
			t.Errorf("Kind(%d).String() = %q, want %q", int(k), got, want)
		}
	}
}

// FuzzSplit checks that no HTML makes Split panic, and that every block it
// returns is well formed.
func FuzzSplit(f *testing.F) {
	for _, seed := range []string{
		`<p><strong>Salary:</strong> £30,000<br>Hours</p>`,
		`<ul><li>One<li>Two<ul><li>Three</ul></ul>`,
		`<h2>About</h2><p>&nbsp;</p><script>x</script>`,
		`</b></b><b><li></p>text`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		for _, b := range Split(src) {
			switch b.Kind {
			case Paragraph, Line:
				if !visible(b.Text) || b.Items != nil {
					t.Fatalf("%s with text %q and %d items", b.Kind, b.Text, len(b.Items))
				}
			case List:
				if len(b.Items) == 0 || b.Text != "" {
					t.Fatalf("list with text %q and no items", b.Text)
				}
				for _, it := range b.Items {
					if !visible(it.Text) {
						t.Fatalf("list item %q", it.Text)
					}
				}
			default:
				t.Fatalf("kind %d", b.Kind)
			}
			if b.Text != strings.TrimSpace(b.Text) {
				t.Fatalf("untrimmed %q", b.Text)
			}
		}
	})
}
