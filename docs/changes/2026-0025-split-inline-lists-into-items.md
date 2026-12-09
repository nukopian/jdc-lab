# 2026-0025. Split inline lists into items

**Status:** shipped, unreleased

**Decisions:** D1 settled: three or more items of at most six words. D2 settled: the ad's header and bold lines stay whole.

**Origin:** roadmap 2026-0025, widened on 2026-12-09 from bullet symbols to bars, from the maintainer's reading ("Some recruiters often use a bar (|) to separate list items")

**Started:** 2026-12-09, in the commit that ships it

**Finished:** 2026-12-09

## Decisions

- [x] **D1.** When is a line of bars a list? Settled with the maintainer
  on 2026-12-09: when it has three or more items, each of at most six
  words. "Full Time | 40 Hours Per Week", two items, reads as one term,
  and a long item is a sentence, not a list's.
- [x] **D2.** Is the ad's header split? Settled the same day: no. Before
  its first block of prose, a line of terms, "Uxbridge | Permanent |
  Full-time", stays whole, as the sieve reads such a line as the job's
  terms and its title again; and so does a line all in bold, which
  later steps may read as a heading (2026-0042 has bold straplines).

## The plan

**Serves:** structure

**What:** in `internal/blocks`, after the bulleted lines are made
lists, a paragraph or line run along with bars becomes a list, each
part an item, and a list's item so run is split into items of its own,
by D1 and D2. A bullet between items (" • ") is made a bar before
cleaning drops it, where the line then splits. Every stage sees the
items: the chunker and the sieve alike.

**Why:** 3,456 lines in 2,957 ads ran a list along one line with bars,
and some with bullets: perks and terms in the summary as one line
("…PLUS Company Van | Fuel Card | All Expenses Paid | Paid Overtime"),
each item unplaced.

**Done when** the split lines are counted and their items' kinds
compared before and after, and the test lines and the embedded share
measured.

## What happened

- **Outcome:** against Done when, met. Over every ad of the samples,
  428 ads change, 2,502 more lines; most lines of bars are in the
  header, have two items, or have a long one, and stay whole. The test
  lines hold at 80% in six kinds; the embedded share at 81.4%.
- **The items' kinds,** before as their line's, after their own: most
  keep it (1,188 the requirements, 494 the benefits, 179 the details);
  108 leave the summary for the details ("£45/hr Umbrella PAYE", "Full
  Time") and 101 for the benefits ("10% in-store discount", "30-35 days
  holiday"); 34 leave the benefits for the summary ("Career
  Progression"). A string of keywords or job titles ("Lead AV Engineer
  | Senior AV Engineer | Smart Home Engineer…") is placed item by item:
  255 such items, left out before as uncategorised, are now the role,
  the requirements or the summary. Item counts don't tell them from
  perks, as titles come five to a line too; reading them as fields is
  2026-0029's.
- **Bullets:** a bullet between words became a bar in every line at
  first, so "You will: • Deliver…" read "You will: | Deliver…" where it
  wasn't split; now only where the line then splits, 42 ads, a header's
  line of terms among them keeping bars where it had bullets.
- **The test lines** are keyed by their place in the ad, which a split
  earlier in five of their ads moved. `cmd/testscore` now finds a test
  line by its ad and text where its place names another line, and so
  does the labels file for the sieve's kinds, built for this record from
  `cmd/lines -sieve`.
- **What's left:** keyword strings, 2026-0029.
