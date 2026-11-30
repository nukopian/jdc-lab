# 2026-0050. An employer's own account of the role isn't boilerplate

**Status:** in progress

**Decisions:** D1 settled: "we", "our" and "us" no longer make a text
talk as a footer. D2 settled: a job line is never boilerplate for being
found mostly elsewhere. D3 settled: 40 texts that change verdict, off
the judged sample, judged before it's accepted.

**Origin:** roadmap 2026-0050, reshaped before work started by what
roadmap 2026-0033's judged sample shows

**Started:** 2026-11-30

## Decisions

- [x] **D1.** What keeps an employer's account of the role out of the
  footer rule? Settled on 2026-11-30: "we", "our" and "us" leave
  `footerWords`, so a text needs a word of applying, getting in touch,
  the agency or its notices to talk as a footer. The item proposed
  keeping a text that names its ad's own title, but only 7 of the 450
  judged texts are found by the key with the title as a placeholder.
  Of the 32 judged texts about the job that the footer rule took, 26
  sit only in the sections that describe the job, as boilerplate does
  too (63 texts), so where they sit doesn't tell them apart. What does
  is how they talk: the account of the role speaks to whoever does the
  job ("you'll look after", "you'll need"), and is caught only by "our"
  or "us" ("each of our residents", "join us"). On the judged sample,
  dropping the three words takes 17 texts about the job (35,664
  characters) out of the footer rule, and 15 judged boilerplate (43,295
  characters), mostly an employer describing itself. Keeping them, but
  not counting them where the text speaks to the worker, was offered:
  13 about the job out, 1 boilerplate. Iain chose the simpler rule; D3's
  check shows what it costs off the sample.
- [x] **D2.** Should job lines found mostly outside the sections that
  describe the job stay boilerplate? Settled on 2026-11-30: no. A text
  phrased as a job's requirement or duty (`JobLine`) is no longer
  boilerplate for being found mostly elsewhere, as it already isn't by
  the footer rule. Of the judged texts this rule took, all 10 job
  lines are about the job, none boilerplate (5,791 characters). The
  rule's other misfilings are text about the job under unmapped,
  summary or benefits headings: a matter of placing sections, roadmap
  2026-0040's.
- [x] **D3.** How is it checked beyond the sample its rules were drawn
  from? Settled on 2026-11-30: of the texts whose verdict changes over
  the whole run, 40 not in the judged sample, drawn at random, judged
  by roadmap 2026-0033's rules, blind to the verdict; accepted if at
  least 32 are about the job or mixed.

## The plan

**Serves:** structure

**What:** keep as a template for the job an employer's own account of a
role, repeated across its ads, where boilerplate's verdict now takes it
as a footer or as found elsewhere.

**Why:** roadmap 2026-0033's judged sample found a large employer's
account of the role ("As a Bank Care Assistant, you could be doing
anything from …", "As a Roadside Technician … you'll deliver expert
mechanical roadside repair") among the largest texts taken out of
search: its ads for one role carry titles in different groups, so the
role's own text counts as repeated across jobs. Of the text the verdict
takes out of search, about a third isn't boilerplate alone
([record](2026-0033-boilerplates-verdict-checked.md)).

**What's known:** see the Decisions. The footer rule took 32 judged
texts about the job, 82,144 characters, and the rule of found
elsewhere 71, 141,917 characters.

**Steps:**

1. Save the run before: `go run ./cmd/pipeline run claude/before-0050`.
2. Failing tests, in made-up text: an account of the role with "our"
   and "us", found mostly at the end of its ads, is a template; a job
   line found mostly elsewhere is a template; a footer with a word of
   applying is still boilerplate, and so is a text found mostly
   elsewhere that isn't a job line.
3. D1 and D2 in `internal/boilerplate`.
4. Run again, `pipeline compare` against the run before, and
   `cmd/boilerplate-check`: how many texts and characters change
   verdict, by rule, and how many characters leave and join what's
   embedded.
5. The judged sample: which of its texts change verdict, by how they
   were judged.
6. D3's 40 texts judged, kept in the private data store, shown to Iain
   first.
7. PIPELINE.md's Boilerplate, the README's figures, and the CHANGELOG.

**Done when** a text about the job that talks of "we", "our" or "us"
but not of applying, or that's phrased as a job line, is a template,
with tests in made-up text; the judged sample's texts about the job
leave boilerplate by more characters than its boilerplate does; D3's
40 pass; a run against the one before shows what else moved; and
PIPELINE.md's Boilerplate says how.

## What happened

Nothing yet.
