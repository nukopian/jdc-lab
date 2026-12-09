# 2026-0029. Keywords and titles read as fields

**Status:** shipped, unreleased

**Decisions:** D1 settled: a closing string of six or more bar-separated items is a `keywords` field, metadata, not embedded.

**Origin:** roadmap 2026-0029; D1 from the maintainer's reading of ad 225682659 on 2026-12-09

**Started:** 2026-12-09, in the commit that ships it

**Finished:** 2026-12-09

## Decisions

- [x] **D1.** How is a string of keywords at an ad's end placed?
  "Installation | Project Engineer | LEV | Dust| Extraction | Duct| Fume
  | Mechanical | Electrical | M&E | Project Management | Greater
  Manchester | Wigan | Warrington", the last line of ad 225682659, sat
  in the requirements. Settled with the maintainer on 2026-12-09: a line
  of six or more short items between bars, in the ad's last few lines,
  is a `keywords` field in the details, metadata, left out of the
  embeddings, whether or not it's in bold. Not boilerplate: about this
  job, not the recruiter's, a median 61% of its items found elsewhere
  in the ad, and some only there ("ISO | NIST | DORA | IEC62443"), so
  kept for filters, keyword search and linking to the taxonomies.
  Position decides, not shape alone: of such lines, 101 are in an ad's
  first three lines, mostly straplines of the job's terms and title,
  which the sieve's header step reads, 25 in the middle, and 20 in its
  last three.

## The plan

**Serves:** taxonomies.

**What:** an ad's keywords become one `keywords` field of the details,
metadata, not embedded: a closing string of keywords between bars, as
D1 settled, and a list under a heading "Keywords" or "Key Words". A
line labelled "Keywords:" is a field already (298 of them over every
ad), so the blocks stage gives the other two that label, and the
headings stage, the chunker and the sieve read them as they read it.

**Why:** a string of keywords isn't the job described: embedded with
the requirements, as ad 225682659's was, it's noise in a vector; kept
as a field, it can be filtered on and linked to the taxonomies.

**Not in this change:** the ad's title as a field of its own. The title
is a chunk of its own already, embedded, and a field of it adds nothing
until it's coded against an occupation taxonomy (roadmap 2026-0031).

**Steps:** failing tests through the sieve: the bold closing line of ad
225682659 and a plain one each a `keywords` field, not embedded; a
strapline atop the ad not; a list under "Keywords" a field of its items.
The change in `internal/blocks`, before the bar split, which a labelled
line is spared. Measured over every ad: the fields made, the lines that
leave the embedded chunks, and the share embedded.

**Done when** the tests pass, ad 225682659's keywords are a field and
not embedded, and the change is measured over every ad.

## What happened

- **Outcome:** against Done when, met. Ad 225682659's closing line is a
  `keywords` field of the details, not embedded. The blocks stage
  labels it, before the bar split, which a labelled line is spared, so
  the chunker and the sieve read it alike.
- **Over every ad** (`chunk -json`, with the classifier, before and
  after): 405 `keywords` fields, against 298, in 104 ads more; 828
  lines leave the embedded chunks (393 the benefits, 319 the
  requirements, 98 the role, 18 the summary), most of them keyword
  items a split had placed one by one ("CNC Machining", "Class 1
  Driver" among the benefits); 58 leave the boilerplate. The share
  embedded holds at 82.5%; the facts at 97,840, against 97,841, a
  field's facts still read.
- **The test lines:** none moves; 80%.
- **Not keywords:** 27 of the 107 new fields are one recruiter's list
  of its own brands ("… Group includes Provide Education | Teachers UK
  | …"), boilerplate before, left out either way, now under the wrong
  label; 7 are closing straplines of terms ("Plumbing Lecturer |
  Caerphilly | 4 days per week | £27,060-£51,963 pro rata"), whose facts
  are still read, and whose pay, a field's, goes to the benefits.
- **What's left:** the title as a field, which 2026-0031 was to code, dropped by the maintainer on 2026-12-09, so none for now; a recruiter's
  brands told from keywords, if the label matters for search.

