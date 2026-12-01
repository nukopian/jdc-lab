# 2026-0047. Remote read only where the job is worked from home

**Status:** in progress

**Decisions:** D1 settled: no requirement on site. D2 settled: in the
chunker. D3 settled: a list, for hybrid too. D4 settled: hybrid. D5
settled: a choice is both, a promise hybrid. D6 settled: home-based is
remote. D7 settled: 2026-0034's ads, and samples judged blind.

**Origin:** roadmap 2026-0047

**Started:** 2026-12-01, in 5d951126c1b151634e943546ca9690b4214cae07

## Measured before the decisions

On 2026-12-01, over the four samples' 27,094 distinct ads, 869 are read
as remote, 2,700 as hybrid, and 289 as both. Of roadmap 2026-0034's
judged ads, 21 of those read as remote are judged against it or for it:
19 against, 2 for; and 1 that's for it isn't read.

Of the 869, by the sentences that name it, an ad counted under each
shape it has:

| Shape | Ads | Such as |
|---|---:|---|
| an option | 256 | "opportunities to work from home", "remote working options" |
| hybrid in the sentence | 209 | "Hybrid, 2 days WFH", "Remote/Hybrid" |
| another sense | 173 | "remote support", "remote GP", "a remote site" |
| days | 167 | "3 days remote each week" |
| negation | 36 | "This is NOT a hybrid or remote role" |
| every sentence one of these | 463 | |
| none of these | 298 | "Location: Remote", "a fully remote role" |

168 ads say home-based and aren't read as remote.

## Decisions

- [x] **D1.** What does remote mean? Settled on 2026-12-01: fully
  remote, with no requirement to be on site. With some travel, as to a
  customer's site, it's hybrid, with a qualifier that says so; with some
  days on site, hybrid. This is narrower than 2026-0034 judged by ("all
  or almost all the time").
- [x] **D2.** Where is it decided? Settled on 2026-12-01: in the
  chunker, as it lists an ad's facts, unless it can be told earlier. In
  `facts.Find`, a line would stop being a line of facts, and move back
  into the embedded text, and headings use the same grammar; so the
  reading is in `internal/facts`, of a sentence, and the chunker lists
  it in place of what `Find` reads, and no chunk's text changes.
- [x] **D3.** Which wordings are the job's? Settled on 2026-12-01: a
  list of those that are, as the other senses are endless, for hybrid
  too ("hybrid role", not "hybrid vehicles"), and the two told apart:
  hybrid jobs are worth finding as well. Any other, and one in a
  negation, is dropped.
- [x] **D4.** Part of the week? Settled on 2026-12-01: days from home or
  in the office make it hybrid, and an occasional visit does too, as D1
  wins over the exception first recommended here.
- [x] **D5.** An option? Settled on 2026-12-01: "remote/hybrid", a
  choice of the two, is read as both; a promise of flexibility
  ("opportunities to work from home") is hybrid only.
- [x] **D6.** Is home-based remote? Settled on 2026-12-01: yes, unless
  there's a requirement to be on site; but not "home-based" care.
- [x] **D7.** How is it checked? Settled on 2026-12-01: 2026-0034's
  judged ads scored again, untuned, with its wider meaning of remote
  said; and judged blind, off the half the rules are tuned on: 40 ads
  read as remote, drawn by ad, at least 34 of them right; the 20
  commonest sentences read from, none wrong; and 20 ads that name it
  and aren't read as remote, at least 15 rightly. As hybrid changes too,
  40 ads read as hybrid, at least 34 right.

## The plan

**Serves:** metadata

**What:** read the work pattern "remote" only where the job is remote
with nothing required on site, and the rest as hybrid, or not at all.

**Why:** roadmap 2026-0034 found filtering on a fact pays where it's
read right, and remote is read wrong: of 21 judged ads it was read in, 2
are remote.

**What's known:** the measurements above.

**Steps:**

1. Save the run before, and every ad chunked.
2. `facts.Arrangements`, of a sentence: remote, hybrid, hybrid for
   remote with travel or visits, or none, by D1 to D6, with failing
   tests first, in made-up text.
3. The chunker lists them in place of `Find`'s remote and hybrid, and
   drops remote where another sentence of the ad makes it hybrid.
4. Chunk every ad again: the ads read each way, before and after; that
   no chunk's text changes; and the time.
5. D7's samples, drawn before any is looked at, judged blind, kept in the
   private data store; and 2026-0034's scored.
6. PIPELINE.md's Facts and Known gaps, the README, and the CHANGELOG.

**Done when** D7's checks pass, with tests in made-up text; no chunk's
text changes; and PIPELINE.md's Facts says how remote and hybrid are
read.

## What happened

Nothing yet.
