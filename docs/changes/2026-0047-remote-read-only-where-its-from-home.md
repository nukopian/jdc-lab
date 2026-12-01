# 2026-0047. Remote read only where the job is worked from home

**Status:** open

**Decisions:** D1 open: what remote means. D2 open: where it's decided.
D3 open: which wordings are the job's. D4 open: part of the week. D5
open: an option. D6 open: home-based. D7 open: how it's checked.

**Origin:** roadmap 2026-0047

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

- [ ] **D1.** What does remote mean? Recommended: as 2026-0034 judged
  it, worked from home, or anywhere, all or almost all the time.
  "Fully", "predominantly" or "mainly remote" are; "remote with
  occasional travel to the office" is.
- [ ] **D2.** Where is it decided? In `facts.Find`, a line would stop
  being a line of facts, and move back into the embedded text, and
  headings use the same grammar. Recommended: in the chunker, as it
  lists an ad's facts, so that no chunk's text changes: a "remote" read
  in a line is dropped, or read as hybrid, by the sentence it's in.
- [ ] **D3.** Which wordings are the job's? Recommended: a list of
  those that are, as the other senses are endless: "fully", "mainly" or
  "predominantly remote"; "remote" before role, position, job, contract,
  work or working, first or based; "remote" alone, or set apart by bars,
  commas, brackets or a label; "work from home". Any other "remote",
  and one in a negation, is dropped.
- [ ] **D4.** Part of the week? Recommended: a sentence that gives days
  from home or in the office ("3 days WFH", "once a week in the office")
  makes it hybrid, unless it's the office that's occasional ("once a
  month"); so does "part remote".
- [ ] **D5.** An option? "Remote/hybrid" or "hybrid or remote" offers
  both, and is read as both. "Opportunities to work from home", "some
  flexibility for remote working" promise neither. Recommended: so, with
  neither value for those that only promise flexibility.
- [ ] **D6.** Is home-based remote? 2026-0034 judged a field role that
  travels remote only where it says it's home-based. Recommended: yes,
  "home-based" is read as remote, as a job seeker searching for one
  wants it; but not "home-based" care, or visits to homes.
- [ ] **D7.** How is it checked? Recommended: 2026-0034's judged ads
  scored again, with remote right for most it's found in; and judged
  blind, off the half the rules are tuned on: 40 ads read as remote,
  drawn by ad, at least 34 of them for it; the 20 commonest sentences
  it's read from, none wrong; and 20 ads that name it and aren't read as remote, at least 15
  of them rightly. The samples name different ads, and 2026-0034's set
  isn't tuned on either.

## The plan

Not yet written: it's written here when work starts.

## What happened

Nothing yet.
