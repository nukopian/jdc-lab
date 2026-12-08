package sieve

import (
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
)

const html = `<p>We're hiring a welder in Leeds.</p>
<p><b>Requirements</b></p>
<ul><li>Coded welding</li><li>A forklift licence</li></ul>
<p><b>Salary</b>: £30,000</p>`

var none = func(string) bool { return false }

func TestChunksInOrderFieldsInTheDetails(t *testing.T) {
	a := OfAd(ads.Ad{ID: "1", Title: "Welder", HTML: html}, none)
	var kinds []string
	for _, c := range a.Chunks {
		kinds = append(kinds, string(c.Kind))
	}
	if got := strings.Join(kinds, ","); got != "title,details,uncategorised" {
		t.Fatalf("chunks %s, want title,details,uncategorised", got)
	}
	if d := a.Chunks[1]; len(d.Fields) != 1 || d.Fields[0].Value != "£30,000" || d.Use != chunk.Metadata {
		t.Errorf("details %+v, want the salary field, as metadata", d)
	}
	u := a.Chunks[2]
	if want := "We're hiring a welder in Leeds.\nRequirements\n- Coded welding\n- A forklift licence"; u.Text != want {
		t.Errorf("uncategorised %q, want %q", u.Text, want)
	}
	if u.Use != chunk.LeaveOut || u.Unmapped != u.Tokens || a.Unclassified != u.Tokens {
		t.Errorf("uncategorised %+v, ad's unclassified %d: want it left out, every token counted", u, a.Unclassified)
	}
}

func TestSameTotalAsTheChunker(t *testing.T) {
	a := ads.Ad{ID: "1", Title: "Welder", HTML: html}
	if s, c := OfAd(a, none), chunk.OfAd(a, none); s.Tokens != c.Tokens {
		t.Errorf("the sieve's ad is %d tokens, the chunker's %d: they share the stages before placement", s.Tokens, c.Tokens)
	}
}

// lineOf returns how the sieve places text as the ad's only line, or,
// after enough lines before it, far from the top.
func lineOf(t *testing.T, text string, top bool) Line {
	t.Helper()
	h := "<p>" + text + "</p>"
	if !top {
		h = "<p><b>About us</b></p>" + strings.Repeat("<p>We make things that people use every day.</p>", 9) + h
	}
	ls := Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h}))
	return ls[len(ls)-1]
}

func TestFactsPlaceTheJobsLines(t *testing.T) {
	for _, c := range []struct {
		text string
		top  bool
		kind string
		by   string
	}{
		{"£30,000 per annum", true, "details", ByPay},
		{"40 hours per week", false, "details", ByHours},
		{"Monday to Friday, 8am to 4pm", false, "details", BySchedule},
		{"This is a full-time, permanent role working with a friendly team in our busy workshop.", false, "job", ByPattern},
		{"Refer a friend and earn up to £250 for every successful referral.", false, "uncategorised", ""},
		{"Acme Recruitment acts as an employment agency for permanent recruitment and an employment business for temporary workers.", true, "uncategorised", ByRecruiter},
		{"We offer temporary, contract and permanent roles across the region.", false, "uncategorised", ByRecruiter},
		{"Temporary / Permanent", true, "details", ByRangeAtTop},
		{"Temporary or permanent", true, "job", ByRangeAtTop}, // "or" is a word: not only facts (chunk.FactLine)
		{"There is the option to make the role permanent for the right person in time.", false, "uncategorised", ""},
		{"Coded welding experience is essential.", false, "uncategorised", ""},
		{"This is a permanent contract with a friendly team in our busy workshop.", false, "job", ByPattern}, // one pattern, not a range
		{"There may be an opportunity to move to a permanent contract, although this is not guaranteed.", false, "uncategorised", ""},
		{"Within 48 hours of your shift you will be paid.", false, "uncategorised", ""},
		{"We have over 40 years of experience. We have placed 200 candidates into permanent positions.", false, "uncategorised", ByRecruiter},
		{"Whether you want to work full-time or part-time, we can help.", false, "uncategorised", ByRecruiter},
		{"Support contract renewals and customer retention activities.", false, "uncategorised", ""},
		{"This is a 6 month contract with a view to extend.", false, "job", ByPattern},
		{"6 month contract", false, "job", ByPattern}, // "6 month" set apart by no separator: not only facts (chunk.FactLine)
		{"Acme Limited, 1 High Street, Bracknell, RG12 1RT.", false, "uncategorised", ""},
	} {
		l := lineOf(t, c.text, c.top)
		if l.Text != c.text {
			t.Fatalf("read %q, want the line %q", l.Text, c.text)
		}
		if string(l.Kind) != c.kind || l.By != c.by {
			t.Errorf("%q (top %v): %s by %q, want %s by %q", c.text, c.top, l.Kind, l.By, c.kind, c.by)
		}
	}
}

func TestLinesAreChunkLinesInOrder(t *testing.T) {
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: html})
	want := chunk.Lines(ss, chunk.AdOf("1", "Welder", ss, none).Chunks, "Welder")
	got := Lines(ss)
	if len(got) != len(want) {
		t.Fatalf("%d lines, chunk.Lines %d", len(got), len(want))
	}
	for i := range got {
		if got[i].Text != want[i].Text {
			t.Errorf("line %d: %q, chunk.Lines %q", i, got[i].Text, want[i].Text)
		}
	}
}

func TestNoLinesNoChunk(t *testing.T) {
	if cs := Of(nil); cs != nil {
		t.Errorf("Of(nil) = %+v, want none", cs)
	}
}
