# 2026-0079. A sieve beside the chunker

**Status:** shipped, unreleased

**Decisions:** D1 settled: six kinds, the pairs filled out in order.
D2 settled: every stage before placement shared, a switch. D3 settled:
facts, the header block, known headings, order, the classifier, the
leftover. D4 settled: pay, hours, schedules and postcodes mark the
job's; a work pattern when it's one, not the recruiter's range. D5 settled:
repetition decides embedding, never kind. D6 settled: a new section
needs a mark, measured with care afterwards. D7 settled: the header
block distilled to facts, title and places. D8 settled: sure
boilerplate, and the rest uncategorised and counted. D9 settled: the
differences judged, the judged sets in six kinds, the panel, the time.
D10 settled: the classifier in six kinds, on what order leaves unsure.
D11 settled: the pages' chunks in tabs, the sieve's first. D12
settled: who a line is about, a second label before its kind. D13
settled: who'd suit, then a call to apply, is a desirable requirement.
D14 settled, amended: a job paragraph's boilerplate sentences taken
out, a boilerplate paragraph kept whole. D15 settled: a safeguarding statement is a requirement. D16
settled: enhanced pay is a benefit. D17 settled: the right to work a
requirement, a fact read by its whole sentence, visa sponsorship always
looked at.

**Origin:** roadmap 2026-0079, from a discussion on 2026-12-08, after
judging 2026-0040's test lines

**Started:** 2026-12-08, after 9bcf4fc6dc3eae2892214daade2adf15849726f8

**Finished:** 2026-12-08

## Why

Judging 2026-0040's test lines showed which kinds are hard to tell
apart: the role from the responsibilities, and the requirements from
the desirable. The chunker also finds boilerplate first, by repetition
and rules, and the rest of the ad is placed around it. Boilerplate is
defined by what it isn't, whatever the job, which is hard to find
directly: 2026-0033 judged about a third (35%, ±8) of what it took out
of search not boilerplate alone, and two of the four commits that
slowed chunking most (2026-0077) take the job's lines back from it.

The lab's cheapest tools find the job's own lines most surely: grammars
read facts, known headings place sections, and an ad's sections come in
an order. A sieve takes those out first, and what's left is the
boilerplate, or lines no step could place, which are worth counting.

## Measured first, on 2026-12-08

On the latest run's 758,299 lines of 29,239 ads, and the 214 judged
test lines of 2026-0040, with a scratch program, not shipped.

- **The pairs merged.** Scored with the role taking in the
  responsibilities and the requirements the desirable, without
  retraining, every method places more of the judged lines:

  | | 8 kinds | with D11 of 2026-0040 | 6 kinds |
  |---|---|---|---|
  | rules | 47% | 54% | 59% |
  | word-count | 48% | 53% | 62% |
  | bge-small | 58% | 65% | 74% |
  | Qwen3.5 4B | 68% | 73% | 79% |

  bge-small, trained on eight kinds, places 81% of the unmapped lines
  and 84% of the wording's with six.
- **Boilerplate holding a fact:** 9,673 of 88,136 boilerplate lines
  (11.0%). Work patterns, 5,934, are mostly an agency's notice of the
  contracts it offers; pay, 2,709, hours, 994, and schedules, 848, are
  mostly the job's own terms, written alike across an employer's ads,
  but for referral rewards. 2026-0033 found the same: of 120 judged
  texts in boilerplate holding a fact, 45 stated one of the job.
- **Boilerplate under a heading of a job kind:** 27,889 of the 88,136
  (31.6%): 12,412 under the requirements, 9,891 the benefits, 1,920 the
  responsibilities, 1,793 the details, 829 the desirable, 602 the role
  and 442 the summary. Most are likely an employer's standard lines,
  repeated across its ads: of the job's kind, though perhaps not worth
  embedding.
- **Order:** of 729,060 lines after an ad's first, by the rules' kinds,
  77.5% are the kind of the line before, 14.9% a kind new to the ad,
  and 7.6% go back to an earlier kind; 79.8% and 7.0% with the pairs
  merged. An ad's first line is the summary in 18,828 ads (64%), the
  details in 4,876, boilerplate in 2,956 and the role in 1,648. On the
  164 judged lines with a line before them, the judged kind is the
  rules' kind of the line before in 33.5% (47.6% merged), new to the
  ad in 42.7%, and an earlier kind in 23.8%: order is a strong prior
  over the ad, and a weak one on the lines the rules are unsure of,
  though the line before is the rules' and may be wrong too.
- **The header block:** of 9,461 lines flagged as the header, 3,142
  (33.2%) hold a fact, 267 (2.8%) have only words of the title, and
  6,052 (64.0%) are left. Those left, sampled, are the title in other
  words or longer, places with no postcode, shifts, headings and
  perks: a looser match with the title and the gazetteer
  (`internal/gazetteer`) would take many.

## Decisions

- [x] **D1.** Six kinds? The role takes in the responsibilities, and
  the requirements the desirable, in the sieve, KINDS.md, the judged
  sets (mapped, not judged again) and the classifier's labels;
  2026-0080 splits them again by their shape. Recommended: yes, as
  measured above; the chunks keep the eight until 2026-0080 can give
  them back, so the sieve's chunks show the merged pairs meanwhile.
  Settled on 2026-12-08, as recommended: the role and the requirements
  are filled out with every line of their pairs, in the order they
  come.
- [x] **D2.** What the sieve shares, and how it's chosen? Recommended:
  every stage before placement, blocks, headings, facts and places,
  shared; only placing the lines differs, chosen by a switch on
  `chunk`, `chunkd` and the pipeline, so both run on the same ads and
  can be compared line by line.
  Settled on 2026-12-08, as recommended.
- [x] **D3.** The order of its steps? Recommended: facts; the header
  block (D7); lines under a known heading; the rest in order (D6); the
  classifier on what order leaves unsure (D10); the leftover (D8). Open
  within it: where the employer's account of itself is taken, which
  the rules place well (78% of the employer's flagged lines).
  Settled on 2026-12-08, as recommended.
- [x] **D4.** Which facts mark a line as the job's? Measured: pay,
  hours and schedules mostly do, work patterns mostly don't, and
  referral rewards look like pay. Recommended: pay, hours, schedule and
  postcode do, with 2026-0063's cues for an agency's range and a
  referral reward; a work pattern alone doesn't.
  Unsure where a work pattern sits near the top, so measured on
  2026-12-08, of the lines with one: in an ad's first three tenths,
  822 are boilerplate and 12,659 not, and those 822 read as the job's
  own ("The duration of the contract is 12 months"); in its last two
  tenths, 4,347 and 4,049, the boilerplate there mostly the recruiter
  describing itself, a range of patterns ("acts as an employment agency
  for permanent recruitment and an employment business for the supply
  of temporary workers"); under the applying and legal headings, all
  1,703 boilerplate. What tells them apart is who the line is about
  (D12) more than where it is. Proposed: pay, hours, schedules and
  postcodes mark a line as the job's, but for referral rewards
  (2026-0063's cues); a work pattern does when its sentence names one
  pattern and isn't the recruiter's about itself; a range of patterns
  is the recruiter's, wherever it is; and in the first three tenths of
  an ad, or before its first heading, a work pattern is the job's unless
  the sentence is plainly the recruiter's.
  Settled on 2026-12-08, as proposed.
- [x] **D5.** Repetition across ads: kind, or embedding? Recommended:
  it no longer decides a line's kind; a line repeated across many ads
  keeps the kind its heading or place gives it, and repetition decides
  only whether it's embedded, so an employer's standard requirement is
  still a requirement, listed, not embedded again in every ad.
  Settled on 2026-12-08, as recommended: repetition alone is no reason
  to give a line a kind, boilerplate least of all.
- [x] **D6.** What marks a new section? A line goes on with the section
  before it unless something marks a new one. Recommended: a known
  heading always does; so do a change between prose and a list, a run
  of facts, and the employer's prose; the summary is taken as first
  until something else starts. Measured: 92% of lines are the kind of
  the line before or one new to the ad, and 64% of ads open with the
  summary.
  Settled on 2026-12-08, as recommended, and measured with care once
  built, so that a wrong start carried down an ad is seen: how often
  the order's call is overturned by a later step, and the judged lines
  that follow a misplaced one.
- [x] **D7.** The header block: facts out, then what's the title again,
  by a looser match than every word (a share of the words, or the
  title's words in any order), places by the gazetteer; what's left
  goes on to the next steps. Recommended, with the match judged on a
  sample.
  Settled on 2026-12-08, as recommended.
- [x] **D8.** The leftover: what's surely boilerplate, and the rest
  uncategorised? Recommended: boilerplate where the evidence is
  strong, repeated across employers, or under an applying, legal or
  company heading; the rest uncategorised, counted in every run as a
  figure to bring down, and laid out to judge, as `cmd/labelcheck`
  does, to feed the rules and the classifier.
  Settled on 2026-12-08, as recommended.
- [x] **D9.** How are the two compared? The judged lines are all
  flagged, the hardest, so they say nothing of the lines the chunker
  places well. Recommended: on every ad, the lines whose kind the two
  differ on, counted, with a sample of them judged by hand; the 214
  test lines and D2's 290 of 2026-0040, scored in six kinds; the
  review panel of 2026-0071; and the time over every ad.
  Settled on 2026-12-08, as recommended.
- [x] **D10.** The classifier's place? 2026-0040's bge-small places what
  the rules flag; in the sieve, it would place what order leaves
  unsure, in six kinds, retrained on six. Recommended: so; 2026-0040's
  step 7, running it from Go, waits on this, so as not to build it into
  a chunker about to change.
  Settled on 2026-12-08, as recommended.
- [x] **D11.** The pages' tabs? Every page that shows an ad beside its
  chunks, `chunk -pages` and `chunkd`'s, shows the chunker's and the
  sieve's chunks in tabs, the sieve's first. Recommended: so, the
  normalised job description following the tab chosen.
  Settled on 2026-12-08, as recommended.
- [x] **D12.** Who or what is a line about: the job, the candidate, the
  client or the recruiter? Raised on 2026-12-08 as the top of a
  decomposition from the top down: once a line's subject is known, it
  can be only one of a few kinds within it, so the second choice is
  small and closed. Roughly: the job, the summary, the role and its
  duties, and the details, the setting among them; the candidate, the
  requirements, the desirable and the checks; the client, the
  employer's account of itself; the recruiter, an agency's notice,
  applying, legal text and referral rewards. It divides what's now
  boilerplate into the client's text and the recruiter's, which are kept
  differently, and answers D5's question, as the job and the candidate
  are embedded and the client and the recruiter mostly not. Its cues are
  cheap: who speaks to whom, "you will", "we are", "our client", "the
  successful candidate". A line is classed by what it's about, not by
  who says it: "our client is a leading school" is the recruiter's
  words about the client. The benefits are the job's terms. A line
  mixing two, an agency's notice with a term of the job, is split by
  its sentences. Recommended: a second label beside the kind, not in
  its place, taken after the facts and before the kinds; tried first by
  judging about 100 lines by subject, to see whether it's easier to
  judge than the kind, and scoring the cues and Qwen against them.
  Settled on 2026-12-08, as recommended.
- [x] **D13.** A line saying who'd suit and then calling them to apply
  ("If you're an experienced SEN Teaching Assistant looking for a
  permanent role in Croydon, we'd love to hear from you"): applying, or
  of the candidate? Raised on 2026-12-08 from step 6's judging, where
  the judge, by a rubric of mine, took it as applying, and the sieve
  too. Settled on 2026-12-08 by the maintainer: a desirable requirement
  masquerading as a call to action, so the requirements in six kinds,
  with any facts it states of the job; a line that says nothing of who'd
  suit ("If you're interested, apply today") is applying still. KINDS.md
  gives it as a hard case, and the judged lines so worded are judged
  again by it.
- [x] **D14.** Should a line be placed sentence by sentence? Raised by
  the maintainer on 2026-12-08, judging where the sieve and the chunker
  differ: a paragraph is often several kinds, "This is a permanent role.
  You must have current UK right to work to be considered. HRGO are a
  recruitment agency…", a term, a requirement and boilerplate; "Then get
  in touch! Kingston Barnes is currently recruiting for a QHSE Manager…",
  applying and then the role. The walls stage splits only long walls of
  text into sentences; a paragraph of two or three stays one line, and
  takes one kind. Four of his nine can't-tells were such paragraphs.
  Recommended: yes, a line of more than one sentence is split into its
  sentences before placement, each placed on its own, and a run of
  sentences of one kind kept together in its chunk, so a section reads
  as written; in the sieve first, behind its switch, and measured on
  every ad and the judged lines, the chunker's lines to follow if it
  pays. It touches every step's counts, so it's a step of its own, not
  a cue. KINDS.md's "A line is never split" would change with it.
  Settled on 2026-12-08 by the maintainer, as recommended, but with
  comparative data to see before committing to it fully: built behind
  the sieve's switch, its placements compared with the sieve's line by
  line, on every ad and on his judged lines, before it's kept, and
  before KINDS.md's "A line is never split" changes.
  Amended on 2026-12-08 by the maintainer, after judging 60 sentences:
  a sentence's own kind was right on 14 and its paragraph's on 40, as a
  paragraph is the recruiter's as a whole when one of its sentences says
  so, and split, its other sentences lose the cue and take a heading's
  or the opening's kind. Only a boilerplate sentence in a job paragraph
  was better taken out, 9 right to 3. So: a paragraph is placed whole,
  as before; a job paragraph of more than one sentence then has any
  sentence the recruiter's or the client's by itself taken out, as
  boilerplate, and the rest keeps the paragraph's kind; a paragraph
  placed boilerplate is kept whole. Still behind the switch, and
  measured on a fresh sample before it's kept.
- [x] **D15.** Is a safeguarding statement a requirement? "The school is
  committed to safeguarding and promoting the welfare of children and
  young people… All appointments are subject to an enhanced DBS check":
  the maintainer judged all three such lines requirements, whatever the
  heading ("The school offers:", "Benefits of working at…"); the sieve's
  policy and notice cues call them boilerplate. Recommended: yes, a
  statement of safeguarding is a requirement, as the checks it brings
  are (KINDS.md's "checks" in the requirements); "committed to
  safeguarding" leaves the cues, and KINDS.md gains it as a hard case.
  Equal opportunities and diversity stay boilerplate.
  Settled on 2026-12-08 by the maintainer, as recommended: "I think it
  has to be a requirement."
- [x] **D16.** Is enhanced pay a benefit? "Premium overtime rates at an
  additional £1 per hour", "Enhanced evening and weekend pay at an
  additional 50p per hour", "Opt-in Guaranteed Overtime… at £30 per
  hour": the maintainer judged them benefits; the sieve called them
  requirements or the summary, by their heading. KINDS.md's D13 of
  2026-0040 makes bare pay the details, and pay with perks the benefits.
  Recommended: yes, pay above the job's rate, for overtime, unsocial
  hours, or as a bonus, is a perk of pay, the benefits, by its wording,
  wherever it is; the job's base rate stays the details. KINDS.md gains
  it as a hard case.
  Settled on 2026-12-08 by the maintainer, as recommended.
- [x] **D17.** Is a statement of the right to work a requirement, and
  does it keep a fact from the job? The maintainer found "NOTE: Only
  candidates with permanent, unrestricted UK working rights will be
  considered, as visa sponsorship is not offered for this position."
  as "job", held by its "permanent" as a work pattern (D4). Of the run's
  lines that speak of the right to work, working rights, eligibility or
  permission to work, a work permit or sponsorship, about 2,500, 1,570
  are requirements, by their heading or as D15's safeguarding; the
  rest are uncategorised (315), benefits (308), boilerplate under an
  applying or legal heading (about 340), the role (about 175), the
  summary (about 130) or the job's (about 45). Some aren't requirements:
  "professional qualification sponsorship" is a benefit, "Run
  compliance reporting (right to work, …)" a duty, and visa sponsorship
  offered a benefit. Recommended, as the maintainer put it, reading the
  whole sentence, not the word: a sentence that says what the candidate
  must hold (the right to work, working rights, eligibility or
  permission to work, a valid permit) or that sponsorship isn't
  offered is a requirement, wherever it is, as D15's safeguarding is,
  by a grammar cue, rightToWork, that needs it said as a need ("must",
  "only", "have", "hold", "unable to offer", "no sponsorship"), not
  only named. And a fact is the job's only if its sentence is about
  the job: in a sentence the cue holds, "permanent", "full" or
  "unrestricted" is of the candidate's right, not a work pattern, so it
  gives no fact; the same test of the sentence, not the word, for
  "contract" ("eligible young people on the contract"). 40 of the
  lines it moves judged before it's kept. Done with 2026-0040's step 7.
  Settled on 2026-12-08 by the maintainer, as recommended, adding that
  any mention of visa sponsorship is a signal to look closer: a
  sentence naming it is always asked the cue, a need ("not offered",
  "unable to sponsor", "without sponsorship") making it a requirement
  and an offer ("visa sponsorship available") the benefits, wherever
  it is, and it gives no fact of the job.

## The plan

**Serves:** structure

**What:** a second way to place an ad's lines, beside the chunker's,
chosen by a switch, sharing every stage before placement. It takes out
first what's surely the job's, and reads the rest in order; what's left
is boilerplate where that's sure, and uncategorised otherwise, counted.
Six kinds, the role and the requirements filled out with their pairs
(D1), and a second label, who a line is about (D12).

**Why:** see Why, above, and Measured first.

**What's known:** the decisions, D1 to D12; the measurements above;
`chunk.Lines` and `cmd/lines`, which give every line with its heading,
kind and flag; the facts package, with 2026-0063's cues for an agency's
range and a referral reward; the gazetteer; 2026-0040's judged sets,
its scoring, and bge-small; `cmd/labelcheck`'s page for judging lines;
`internal/page`, whose left panel already has tabs; `pipeline compare`.

**Steps:**

1. Six kinds in KINDS.md, and the judged sets and scoring mapped to
   them (D1).
2. The switch, on `chunk`, `chunkd` and the pipeline, with the sieve's
   placement in a package of its own that takes the shared stages'
   output (D2).
3. Facts, marking the job's lines by D4's rule.
4. The header block: facts, the title by a looser match judged on a
   sample, places by the gazetteer (D7).
5. Lines under a known heading.
6. Who a line is about (D12): about 100 lines judged by subject first,
   then the cues, scored against them, and Qwen.
7. The rest in order (D6), counting every call a later step
   overturns.
8. The classifier, retrained in six kinds, on what order leaves unsure,
   run in Python on the sieve's output for now (D10).
9. The leftover: sure boilerplate, and the rest uncategorised, counted
   in every run and laid out to judge (D8).
10. The pages: the chunker's and the sieve's chunks in tabs, the
    sieve's first (D11).
11. The comparison (D9): every line the two place differently, counted
    by kind and sampled to judge; the judged sets in six kinds; the
    review panel of 2026-0071; the time over every ad; and the judged
    lines that follow a misplaced one (D6).

**Done when** the sieve and the chunker are compared on the same ads,
on judged lines and on how long they take, and the better is the
chunker's default, or this record says why not.

## What happened

- **Step 1, on 2026-12-08:** [KINDS.md](../KINDS.md#six-kinds-for-the-sieve)
  gives the six kinds beside the eight, which the chunker keeps.
  Scoring was a scratch script till now; `internal/score` and
  `cmd/testscore` score in eight kinds or six, with or without
  2026-0040's D11, weighting each flag back as before, and give the
  same figures as the scratch scoring for every method: 47%, 48%, 58%
  and 68% in eight kinds for the rules, the word-count classifier,
  bge-small and Qwen3.5 4B; 54%, 53%, 65% and 73% with D11; 59%, 62%,
  74% and 79% in six.
- **Step 2, on 2026-12-08:** `internal/sieve` places an ad's lines,
  sharing the stages before placement with the chunker through
  `chunk.SectionsOf`, and ending as it does, through `chunk.Titled`,
  the title first and the totals counted. With no step yet, every line
  is in one `uncategorised` chunk, left out, its tokens counted as
  unclassified. `-sieve` chooses it on `chunk`, `chunkd` (the service's
  `Sieve`), `view` and `pipeline run`, which hands it to the view. With
  it off, `chunk -json` over all 29,239 ads is the same byte for byte,
  and so is every file of a pipeline run; with it on, `chunk` runs on
  every ad, in 8 s, its tokens totalling the chunker's, 15,126,172.
  `pipeline compare` reads only the stages' summaries, which don't
  depend on the chunks, so step 11 needs the two ways' kinds compared
  line by line.
- **Step 3, facts, on 2026-12-08.** A line stating a fact of the job is
  the job's, by D4's rule: kind details if it's only facts
  (`chunk.FactLine`, the chunker's own test), and kind `job` otherwise,
  for a later step to give its kind. The chunker's cues from 2026-0063
  are exported for it (`AgencyNotice`, `NotPay`, `WithoutOffered`,
  `ContractKinds`), the chunker's output unchanged byte for byte.
  `cmd/lines -sieve` writes every line as the sieve places it, with the
  rule that did, and counts them.

  The first draft was judged on 40 lines of each rule, 280, drawn at
  random, shuffled and blind to the rule, by a Claude subagent against
  a written rubric (in the data store's runs, not committed). Its
  misses were fixed by cues in the sieve alone, each checked against
  the sample: a recruiter's notice or account of itself anywhere in a
  line ("whether you're looking for…", "we specialise in…", "we have
  over 40 years…") makes none of the line's facts the job's; hours or a
  schedule to reply or call in ("within 48 hours", "telephone… between
  0800 and 1700") aren't the job's, nor a postcode in a company's legal
  address; permanence only perhaps later ("an opportunity to move to a
  permanent contract… not guaranteed") isn't a pattern; and "contract"
  is a work pattern only where it's said of the job ("a contract role",
  "6 month contract"), the grammar reading "contract documentation" and
  "a Contracts Manager" as one, and "permanent contract" as two, a
  range ([roadmap 2026-0082](../../ROADMAP.md#2026-0082-contract-read-as-a-work-pattern-only-where-its-one)).
  A cue for ranges said in the plural near the top was tried and
  dropped: it left out as many lines of ads for several jobs as
  recruiters' lines it caught. Scored again on the same sample:

  | rule | lines | right, first draft | right, now |
  |---|---|---|---|
  | pay | 21,962 | 40/40 | 40/40 |
  | schedule | 10,365 | 39/40 | 40/40 |
  | hours | 3,942 | 38/40 | 40/40 |
  | postcode | 441 | 34/40 | 40/40 |
  | work pattern | 20,977 | 26/40 | 34/40 |
  | contracts near the top | 348 | 31/40 | 37/40 |
  | a recruiter's notice or range, left | 4,480 | 40/40 | 40/40 |

  Of the 9 lines still wrong by the judge, 5 are its own slips:
  "Hybrid working", three times, which the rubric's list of patterns
  left out, "Permanent position with an established Main Contractor",
  and a line giving the job's pay. Every line judged the job's is still
  placed. On every ad: 20,907 lines details, 30,316 the job's, 707,076
  uncategorised (93%); the facts step takes 7% of the lines. Of the
  details, 11,813 hold pay and 6,118 a schedule; of the job's, 17,515 a
  work pattern and 10,149 pay. Whether a line is only facts matched the
  judge's answer for 173 of the 217 sampled lines placed (80%): 28
  details it judged more than facts, many of them an address with its
  postcode, which `FactLine` counts as facts, and 16 of the job's it
  judged only facts. `chunk -sieve` over every ad takes 32 s with the step,
  8 s without: reading facts is the cost, as in the chunker's 28 s.
- **Step 4, the header block, on 2026-12-08.** Of the lines atop the ad,
  before its first sentence (the chunker's header flag, the same test),
  those the facts step left are distilled (D7): a line only of places'
  names is the job's location, by the chunker's own test of a line of
  places (`chunk.PlacesLine`, the ads' own locations), not the
  gazetteer, which the chunker doesn't use and which can wait until the
  ads' locations fall short; and the title again, in other words or with
  a few more, is kind `title again`, left out, as the title's chunk
  embeds it. A line is the title again if it shares two of the title's
  content words, or all of a title of one, adds at most three of its
  own, and isn't a sentence or anyone speaking: "We're hiring a welder
  in Leeds." is the summary, for the order step, not the title again.

  On every ad: 1,538 lines the title again and 427 places, 1,965 in
  all. Of the header flag's 9,461 lines, the facts step and this place
  5,056; 4,405 are left (47%), mostly a setting or sector ("Care Home",
  "Social Housing Refurbishment"), slogans, references and perks. Judged
  blind, 40 of each: places 38 of 40, the 2 others "Based in Preston"
  and "Based in Droitwich", places all the same, which the rubric was
  too strict on; the title again 33 of 40, the 7 others adding a word
  a reader would want, a second job ("Quality Inspector / Engineer"), a
  shift ("NIGHTS"), a setting ("School Maintenance Caretaker"). No
  count of the words a line adds sets those apart: the judge took 25
  that add one to three words ("Nursery Practitioner - Erdington",
  "Health Care Assistant - days") and turned down 6 that add as few, so
  the rule stays, and what such a line adds is left out of the
  embeddings, there to see in its chunk: one for the review rounds.
- **Step 5, known headings, on 2026-12-08, built before the subject
  step, which D12 put first.** A line under a heading of a job's kind
  (summary, role, responsibilities, requirements, desirable, benefits,
  details) takes it, in six kinds, whether no step placed it or the
  facts step left it the job's without a kind; a heading goes over its
  lines in their chunk. Prose under a details heading is left for the
  later steps (`chunk.Prose`, 2026-0070), which at first it wasn't:
  5,952 lines the chunker embeds as the summary were details. A
  heading's kind is the one the shared stages read, so every heading
  they learn to map, the sieve places by too.

  On every ad: 557,341 lines placed by their heading; the sieve's
  chunks embed 65.4% of the ads' text, the chunker's 77.3%, and 31.4%
  is uncategorised. The chunker gives 26,214 of those lines another
  kind, all but a few hundred boilerplate where the sieve gives the
  heading's: 12,215 under the requirements, 9,496 the benefits, 2,449
  the role. Judged blind in six kinds, by KINDS.md, 40 of each of the
  five commonest differences:

  | sieve | chunker | sieve right | chunker right | neither |
  |---|---|---|---|---|
  | requirements | boilerplate | 13 | 18 | 9 |
  | benefits | boilerplate | 3 | 34 | 3 |
  | role | boilerplate | 9 | 17 | 14 |
  | summary | role | 0 | 40 | 0 |
  | summary | boilerplate | 8 | 11 | 21 |

  The chunker was right on 120 of the 200, the sieve on 33. What a
  heading gives isn't what's under it at an ad's foot: applying
  ("Apply today with your CV…"), privacy and equal-opportunities
  notices, an agency's notice of itself and the employer's pitch sit
  under the last heading, as nothing heads them. The chunker finds them
  as text ads repeat; they're boilerplate by what they're about, the
  recruiter or the employer, which is D12's step, settled to come
  before the kinds and built after them here. And under a summary
  heading ("Overview", "Position Overview"), a list of duties is the
  role, by the wording the chunker reads it by. Next, then: the subject
  step before the headings, the chunker's wording for a summary
  heading's tasks, and the same 200 lines scored again.
- **Step 6, who a line is about, the recruiter's half, before the
  headings, on 2026-12-08.** A line that's the recruiter's is
  boilerplate (D12, D8): applying, by its opening (`internal/wording`)
  or a call to apply within it ("Apply today with your CV", "please
  apply", "to find out more"); a notice, by its opening or within it, an
  agency's notice of itself, privacy, equal opportunities, how
  applications are handled ("treated in the strictest confidence", "we
  reserve the right to close the vacancy early"), a referral scheme; and
  the lines the facts step found the recruiter's. The agency cue is
  narrower than `chunk.AgencyNotice`, whose "acts as a" would take a
  duty ("Act as the first point of contact"). And the headings step
  reads a summary heading's lines, and a role heading's items, by their
  wording, as the chunker does: "Overview", then "Manage customer
  orders…", is the role.

  On step 5's 200 judged lines the sieve was then right on 130, the
  chunker on 120, and on 139 once the footer's phrases the sample showed
  were added; so a fresh 200 were drawn, 40 of each of the five
  commonest differences now, none judged before, and judged blind as
  before:

  | sieve | chunker | sieve right | chunker right | neither |
  |---|---|---|---|---|
  | boilerplate | requirements | 33 | 4 | 3 |
  | boilerplate | benefits | 35 | 1 | 4 |
  | boilerplate | summary | 25 | 8 | 7 |
  | benefits | boilerplate | 10 | 21 | 9 |
  | requirements | boilerplate | 10 | 20 | 10 |

  The sieve was right on 113 and the chunker on 54. Weighted by how many
  lines each difference has, of the 20,225 they cover, about 51% and
  31%. Where the sieve still loses, a benefits or requirements heading
  holds the employer's pitch ("We're proud to have been recognised as
  Employer of the Year"), the client's half of D12, still to come; and
  its cues take a few lines of the job's ("Committed to safeguarding and
  inclusive education" among the requirements, "Applications are
  welcome from English teachers at any stage"). On every ad: 38,798
  lines boilerplate, 144,383 uncategorised, and 24,166 placed otherwise
  than by the chunker, of 758,299.
- **The client's half of who a line is about, on 2026-12-08.** In
  prose, the employer speaking of itself in words of pride, awards,
  history, values or standing is its pitch, boilerplate ("We're proud
  to have been recognised as Employer of the Year"); not its setting,
  what it is, whom it serves and its size (`boilerplate.SettingLine`,
  2026-0053), which is the summary; nor a line saying who's sought,
  however proudly ("TeacherActive is proud to be working with a SEMH
  provision… looking to appoint…"), which is the job's, as the
  chunker's `jobSentence` has it; nor a perk offered to the reader. The
  recruiter's statements of policy, equal opportunities, diversity,
  safeguarding, count only in prose: in a list's item they're a
  requirement ("Committed to safeguarding and inclusive education").
  Sparing a call to apply in a line that shares a word with the title
  was tried and dropped: the judge takes "If you're an experienced SEN
  Teaching Assistant…, please apply" as applying, and it lost 25 lines
  of step 6's sample to save fewer.

  A fresh 200, none judged before, 40 of each of the five commonest
  differences, judged blind (the judge read each line's first 300
  characters): the sieve right on 105 and the chunker on 73 at first,
  about 49% to 36% weighted by the differences' sizes, the pitch taking
  sentences that say who's sought; 118 to 73 with that guard. Over all
  600 lines judged where the two differ, scored as the sieve now stands:

  | sample | sieve right | chunker right |
  |---|---|---|
  | step 5's | 148 | 120 |
  | step 6's | 121 | 54 |
  | the client's | 118 | 73 |
  | all 600 | 387 | 247 |

  The cues were refined with each sample in view, so the margin flatters
  the sieve somewhat; each fresh sample, scored before its refinement,
  had it ahead too. On every ad: 45,835 lines boilerplate, 7,377 of them
  the pitch; 138,983 uncategorised; the two differ on 24,529 of 758,299.
  Where the sieve still loses, a benefits or requirements heading holds
  text that isn't of its kind, most often at the section's end. The
  maintainer noted that such a line is easy to spot at the end of the
  wrong section, and as easy to place again: a step that re-places a
  line, as well as one that places it, is to be planned for, alongside
  D6's count of the calls a later step overturns.
- **D13, who'd suit then a call to apply, on 2026-12-08.** The
  maintainer took "If you're an experienced SEN Teaching Assistant
  looking for a permanent role in Croydon, we'd love to hear from you",
  which the judge had called applying, as a desirable requirement
  masquerading as a call to action (D13). KINDS.md has it as a hard
  case; the sieve places a line opening "If you're", "If you are" or
  "If you have" in the requirements, with its facts, unless it says only
  that the reader is interested. 11,004 lines open so, 7,049 of which
  the sieve had called applying; 9,172 are now the requirements. The 76
  judged lines so worded were judged again by KINDS.md's new row: 55
  the requirements, 21 boilerplate, every one of those only a call to
  apply or contact. The sieve is right on 73 of the 76, the chunker on
  19; over all 600 judged where the two differ, 388 to 243.
- **Step 7, the rest in order, on 2026-12-08.** After the headings, the
  lines no step placed (D6): the ad's opening, before any heading, is
  the summary until a list begins, but for a line whose opening gives
  another kind (`internal/wording`) and a line of the job's facts, which
  wait for the classifier, as an ad with no headings sets out its terms
  and perks after its summary; prose under a details heading is the
  summary or what its opening gives, as the chunker has it (2026-0070);
  under an applying or legal heading, boilerplate; under the company's,
  a line worded as a kind is that, its setting, a line of the job's
  facts or saying who's sought the summary, and the rest boilerplate
  (D8); and under an unmapped heading, the kind most of its lines'
  openings give, if half of them give one. At first the company's rule
  took every line under its heading as boilerplate, the job's lines
  ("This is a full-time, permanent role…") with them; the tests caught
  it. And the re-placing the maintainer asked for: a line closing a
  section, placed by its heading, whose opening says another kind ("Free
  parking" closing the requirements), is placed again by its opening,
  past any line no heading placed: 1,209 lines, 617 to the role, 435 to
  the requirements and 157 to the benefits.

  On every ad: uncategorised from 137,370 lines to 51,003 (6.7%), and
  12,499 the job's without a kind, for the classifier; the sieve's
  chunks embed 75.1% of the ads' text, the chunker's 77.3%. On
  2026-0040's 214 test lines, in six kinds (`cmd/testscore -kinds 6`):

  | flag | rules | bge-small | sieve | sieve, bge-small on what it leaves |
  |---|---|---|---|---|
  | unmapped | 43% | 81% | 20% | 82% |
  | header | 72% | 45% | 50% | 66% |
  | employer | 78% | 56% | 69% | 69% |
  | wording | 90% | 84% | 90% | 90% |
  | all | 59% | 74% | 41% | 79% |

  The sieve with the classifier on the lines it leaves places 79% of
  the flagged lines rightly, as Qwen3.5 4B does, against the rules' 59%
  and the classifier's 74% alone; bge-small was trained on eight kinds,
  scored here in six. The header's lines are its weak spot, 66% against
  the rules' 72%. A fresh 200 judged blind, 40 of each of the five
  commonest differences after the step: the sieve right on 117, the
  chunker on 45, about 46% to 30% weighted. By the rule that placed the
  sieve's line, the opening's summary was right on 12 of 36 before the
  list and the facts ended it; a heading's kind on 5 of 26 where the
  chunker says boilerplate, more of an ad's footer under its last
  heading, AI screening notices, "No CV required", "If your past
  experience doesn't match perfectly…": a tail better left to the
  classifier and to rules learned from a model's labels (2026-0081) than
  to more patterns.

  **Speed.** With the steps since facts, `chunk -sieve` over every ad
  took 80 s, three runs, against the chunker's 28 s. By the clock and a
  profile, the sieve's own patterns took 47 of its 56 s: the subject
  step tried its applying, notice, policy and pitch patterns on every
  line, and the facts step its cues on every sentence before asking
  whether it held a fact. Now the facts step reads the facts first and
  asks the cues only of a line holding one, and each of the subject's
  patterns is asked only of a line holding one of its words. The
  sieve's lines over every ad are the same byte for byte; the sieve
  takes 24 s rather than 71 s, and `chunk -sieve` 32 s, against the
  chunker's 28 s. Its cues are Go patterns in the code; they're to be
  grammars, phrases as data, as `internal/wording` reads its openings,
  next.
- **The cues as grammars, on 2026-12-08,** as the maintainer asked, in
  the lab's collection, `internal/grammars`, beside the facts' grammars:
  sixteen cues, applying, notices, policy, the pitch, who's sought and
  the rest, each a grammar of its own (`grammars.Holds`), read from a
  data file, `cues.txt`. A cue's phrases are a word list, as headings
  and openings are, found anywhere in a line as whole words in any case;
  what turns on a figure, a gap of a few words or where in the line it
  is, a pattern list in Raku's syntax (`cue ~ pattern`). Each cue its
  own grammar, so that one cue's phrase doesn't hide another's at the
  same place, as the longest phrase wins in a list. Compared with the Go
  patterns they replace on every line and sentence of every ad, 14 of
  16 agreed at once; `applying` missed "an up to date CV", a space in a
  character class being ignored in Raku's syntax unless escaped, which
  was fixed; and `policy` found 175 lines more, "safeguarding,
  equality, diversity", which the Go pattern had meant to and never
  did, as it wanted a space before the comma: mostly duties, so the
  phrase was dropped, not revived. The sieve's lines over every ad are
  the same byte for byte; it takes 24 s, as with the gates, which the
  grammars make needless.
- **A sample for the maintainer, on 2026-12-08.** The Claude judge's
  rubric was wrong at least twice (hybrid working, D13), and most of
  the figures above rest on it, so 100 lines where the sieve and the
  chunker differ, 20 of each of the five commonest differences, half of
  them lines the Claude judge has judged, were drawn for the maintainer
  to judge blind (`cmd/sievecheck`, its page `internal/judgepage`, the
  test set's page made a package of, the test set's own page the same
  byte for byte). His judgements score the sieve and the chunker, and
  the Claude judge.
- **Step 8, the classifier in six kinds, on 2026-12-08** (D10).
  `train_classifier.py --kinds 6` maps a training set's kinds to six
  (`jdclab.classify.six`, as Go's `score.Six`) and trains a six-kind
  head. bge-small, so trained on 2026-0040's set, the rules' sure lines,
  Qwen's labels and the lines judged, three passes, 27 minutes, places
  94.8% of val rightly, 93.5% in eight. On the 214 test lines in six
  kinds, the sieve with it on the lines the sieve leaves:

  | flag | rules | bge-small, 8 | bge-small, 6 | sieve + 8 | sieve + 6 |
  |---|---|---|---|---|---|
  | unmapped | 43% | 81% | 83% | 82% | 85% |
  | header | 72% | 45% | 45% | 66% | 66% |
  | employer | 78% | 56% | 57% | 69% | 69% |
  | wording | 90% | 84% | 84% | 90% | 90% |
  | all | 59% | 74% | 76% | 79% | 81% |

  81%, above Qwen3.5 4B's 79%, with no language model at run time; the
  gain is all on the unmapped lines, the classifier's. It runs in Python
  for now, on the test lines; run on every line the sieve leaves, and
  from Go, is 2026-0040's step 7. The header's lines stay the weak spot.
- **Step 10, the pages in tabs, on 2026-12-08** (D11). `page.Ad` takes
  the sieve's chunks too (`Sieved`); with them, the page shows both
  placements in tabs over the chunks, "By the sieve" first and chosen,
  and the bar of where the tokens go and the normalised description
  follow the tab chosen, the ad as written as before. The tabs are
  radio buttons at the top of the page, styled, with no script, so a
  page is still one file to open offline. `chunk -pages` and `chunkd`'s
  pages always show both; `-sieve` chooses for the text, JSON and YAML
  and `chunkd`'s API.
- **The maintainer, judging, on 2026-12-08:** many sections' headings
  suggest a kind, but the section opens with boilerplate, an employer's
  or an agency's preamble before its lines. The mirror of a section
  closing with what isn't of its kind, which step 7 places again: a
  section's opening run is to be looked at the same way, for step 11.
- **The maintainer on the tabbed pages, on 2026-12-08:** they work
  well; the title as the sieve's opening chunk is right, and so is
  having no responsibilities heading of its own, the role taking them
  in (D1); the details belong above the boilerplate. So the sieve's
  chunks now come in the chunker's order, the embedded first, then the
  details, then what's left out; and its embedded chunks say they were
  placed line by line, each by its step's rule, which `cmd/lines -sieve`
  gives, not all by their heading. The sieve's lines are unchanged,
  byte for byte.
- **The maintainer's judgements, on 2026-12-08:** 100 lines, 20 of each
  of the five commonest differences, judged blind; kept in the data
  store, `judgements/2026-0079-check.jsonl`, with the lines and the page.

  | sieve | chunker | lines | sieve right | chunker right | neither | can't tell |
  |---|---|---|---|---|---|---|
  | requirements | boilerplate | 11,062 | 5 | 9 | 2 | 4 |
  | summary | boilerplate | 6,831 | 4 | 7 | 9 | 0 |
  | boilerplate | summary | 4,156 | 10 | 4 | 5 | 1 |
  | boilerplate | requirements | 3,072 | 17 | 0 | 0 | 3 |
  | boilerplate | benefits | 3,055 | 13 | 0 | 6 | 1 |

  The sieve right on 49 of the 91 judged a kind, the chunker on 20;
  weighted by the differences' sizes, about 43% to 34%. The sieve wins
  where it calls a line boilerplate, 40 to 4, and loses where it gives
  a heading's kind to what's boilerplate. On 22 lines neither was right.
  The Claude judge agreed with him on 35 of the 45 lines both judged a
  kind (78%), its misses mostly the employer's pitch placed rather than
  called boilerplate, so its figures above overstate the sieve somewhat,
  in the same direction. His notes raised D14 to D16; and besides them,
  for step 11: "The Opportunity" heads the role, not the summary; a
  section can open with boilerplate, applying or a legal hedge under a
  heading of the requirements; and the company heading's rule takes the
  job's lines too ("Professional, client facing demeanour", "6 months to
  1 year service: 2 weeks full pay").
- **Step 11, first: D15, D16 and the maintainer's notes, on
  2026-12-08.** Each change scored on his 91 lines judged a kind, the
  chunker right on 20 of them throughout:

  | change | sieve right |
  |---|---|
  | as he judged it | 49 |
  | a statement of safeguarding a requirement, pay above the job's rate a benefit, wherever they are (D15, D16; cues `safeguarding`, `enhancedPay`), before the boilerplate cues | 56 |
  | "The Opportunity" heads the role (17 of 23 lines judged under it were the role), the sieve's alone, the chunker's headings unchanged; under the company's heading, only the employer's prose speaking of itself boilerplate | 57 |
  | footer phrases his notes found, applying through a job board, reasonable adjustments, a salary's disclaimer; "If you're considering…" and "If you'd like to…" only interest, not D13; no D13 under an applying heading | 63 |

  Over every ad, D15 took about 3,700 lines into the requirements, 2,673
  of them from boilerplate, and D16 about 2,000 into the benefits. On
  the Claude judge's 800 lines the sieve went from 519 to 512 right,
  as its verdicts came before D15 and D16 and call a safeguarding
  statement boilerplate. The phrases were found in his sample, so the
  63 flatters them; they're the footer's general wording, not one ad's.
  Few misses left open a section, as he'd seen; more close one, a
  salary note, a values statement, which the closing run's re-placing
  doesn't catch, as it moves a line only to another job's kind.
- **Step 11, the header's lines, on 2026-12-08.** Of the header's test
  lines the rules placed rightly and the sieve didn't, all five were the
  job's terms atop the ad ("Harrow - Full-Time - October Start",
  "Administrator | Crawley | £30,000 - £32,000"), which the facts step
  found the job's, not only facts, and the classifier then called the
  summary. The chunker's own test of a line of terms atop the ad
  (`chunk.TermsLine`), borrowed, places them in the details: the
  header's lines from 66% to 73%, the rules' 72%; on all 214 test lines
  in six kinds, the sieve with the six-kind classifier from 81% to 82%.
  The maintainer's judged lines are unchanged, 63 of 91.
- **D14 behind its switch, on 2026-12-08.** `sieve.Options{Sentences:
  true}`, and `-sentences` with `-sieve` on `cmd/lines` and `chunk`,
  place a paragraph of more than one sentence sentence by sentence,
  every step for each, its position in the ad its paragraph's; in the
  chunks, a paragraph's sentences of one kind in a row are joined again.
  A sentence's ID is its paragraph's and its place, "225657272:3.2". Off,
  the sieve's lines and the chunker's are the same byte for byte. On,
  over every ad:

  | | by paragraph | by sentence |
  |---|---|---|
  | lines | 758,299 | 837,673 |
  | paragraphs split | | 65,057 (8.6%), into 144,431 sentences |
  | split into more than one kind | | 17,981 (2.4% of all paragraphs) |
  | sentences placed otherwise than their paragraph | | 22,624 |
  | embedded share | 75.4% | 75.8% |
  | left for the classifier | 9.5% | 10.2% |
  | `chunk -sieve`, every ad | 37 s | 38 s |

  The commonest: 3,328 sentences of a paragraph placed boilerplate are
  requirements, 2,851 benefits; 1,551 of one placed requirements are
  boilerplate. Of the maintainer's 100 lines, 36 are more than one
  sentence and 24 split into more than one kind: "We're looking for a
  Technical Operator…" summary then requirements, as his note had it;
  "Our clients are seeking an experienced Property Valuer…" summary,
  requirements, summary, boilerplate, his "mix of summary and desirable
  requirements". Split, the cues' gaps show sentence by sentence: "HRGO
  are a recruitment agency…" isn't the notice cue's, and a heading's kind
  still takes a sentence of another ("Then get in touch! Kingston Barnes
  is currently recruiting…" under a benefits heading). His verdicts are
  of paragraphs, so they can't say whether a sentence is placed rightly;
  a sample of sentences, judged, would.
- **Sentences for the maintainer to judge, on 2026-12-08:** 60, 12 of
  each of the five commonest changes from a paragraph's kind to one of
  its sentences' (a paragraph placed boilerplate whose sentence is the
  requirements, 3,328; the benefits, 2,851; the summary, 1,451; the
  role, 584; a paragraph placed requirements whose sentence is
  boilerplate, 1,551), each shown with its paragraph, faintly, blind to
  both kinds (`cmd/sievecheck -sentences`; `internal/judgepage` shows a
  line's context). His verdicts say whether the sentence's kind or the
  paragraph's is right, D14's measure.
- **The maintainer's sentence judgements, on 2026-12-08:** 60, kept in
  the data store, `judgements/2026-0079-sentences.jsonl`.

  | sentence | paragraph | sentences | sentence right | paragraph right | neither |
  |---|---|---|---|---|---|
  | requirements | boilerplate | 3,328 | 0 | 10 | 2 |
  | benefits | boilerplate | 2,851 | 0 | 11 | 1 |
  | boilerplate | requirements | 1,551 | 9 | 3 | 0 |
  | summary | boilerplate | 1,451 | 3 | 9 | 0 |
  | role | boilerplate | 584 | 2 | 7 | 3 |

  The sentence right on 14, the paragraph on 40; weighted, about 17% to
  74%. Placing every sentence on its own, D14 as first settled, is worse
  than placing the paragraph: a boilerplate paragraph's sentences, split
  from the one that marks it, came out the job's. Splitting paid only
  the other way, a boilerplate sentence out of a job paragraph. D14 is
  amended to that; on these 60 it would have 46 right, a figure from the
  sample it was drawn from, so a fresh one is to check it.
- **D14 as amended, behind `-sentences`, on 2026-12-08.** Paragraphs are
  placed whole, as by default; then a job's paragraph of more than one
  sentence has each sentence asked alone, by the steps that ask it of a
  paragraph, whether it's the recruiter's or the client's, and those
  that are taken out as boilerplate lines of their own, the rest keeping
  the paragraph's kind; a paragraph placed boilerplate stays whole. Over
  every ad, 1,495 sentences taken out of 1,473 paragraphs, 1,070 of them
  placed the requirements, 223 the summary, 170 the benefits. On the
  maintainer's 60 sentences, right on 49, against 40 by paragraph and 14
  sentence by sentence, the sample it was drawn from; a fresh one, of
  sentences taken out, is to check it. Off, every output is the same
  byte for byte.
- **The sentences D14 takes out, judged, on 2026-12-08:** 42 fresh, 14
  from each of the paragraphs placed the requirements, the summary and
  the benefits; kept in the data store, `judgements/2026-0079-takenout.jsonl`.
  Rightly taken out: 13 of 14 from the requirements, 13 from the
  benefits, but 2 from the summary, where the 12 others were the
  employer's or the agency's pitch ("Barchester is one of the UK's
  leading healthcare providers…", "TeacherActive is proud to be working
  with a specialist academy…"), which the maintainer judged the summary:
  "the pitch sentences in the summary provide context", as KINDS.md has
  the employer's setting and what it does. So a summary's pitch
  sentences now stay: on the 42, right on 39; on the 60, 49 still; 1,279
  sentences taken out over every ad, nearly all from the requirements
  and the benefits. Whole paragraphs of the opening that the pitch rule
  calls boilerplate are another matter, left for the comparison: he
  judged two of them boilerplate and two the summary.
- **The comparison, on 2026-12-08** (D9), the sieve with `-sentences`
  against the chunker:

  | measure | chunker | sieve |
  |---|---|---|
  | every ad, 758,299 paragraphs: the same kind | 85.4% | |
  | another kind | 5.6% | |
  | left for the classifier | | 9.0% |
  | the maintainer's 91 paragraphs where they differ | 20 right | 63 right |
  | his 60 sentences of mixed paragraphs, and 42 fresh taken out | | 49, 39 right |
  | the 214 test lines in six kinds | 59% | 42% alone; 60% with the chunker's kind for what it leaves; 82% with bge-small in six kinds |
  | the review round's findings of a line's kind, 6 checkable | about even | about even |
  | `chunk` over every ad, interleaved | 28.6–30.2 s | 38.8–39.9 s |
  | embedded share | 77.3% | 75.2% |
  | chunks | 178,846 | 198,711 |

  The sieve places a line rightly more often wherever it was judged, by
  the maintainer three times as often where the two differ, mostly
  boilerplate against a job's kind. On the hardest lines its gain is
  the classifier's: with the chunker's kind for the lines it leaves it's
  level with the rules, 60% to 59%. It's slower by about 10 s, embeds
  2 points less, and lacks the chunker's rule for the employer's pitch
  under a "Why join us" heading (the review round's finding 6). The 85%
  of lines where the two agree weren't judged.
- **The default, decided on 2026-12-08 by the maintainer:** the sieve
  becomes the default once the classifier runs from Go (2026-0040, step
  7), not now with the chunker's kind as its fallback, which would run
  both placements to be level on the hardest lines. Back to Next, its
  last step waiting on 2026-0040.
- **D17, on 2026-12-08,** built for 2026-0040's step 7: the grammars'
  rightToWork and sponsorship cues, asked in the step that places a
  line by what it says, after safeguarding; and in the facts step, a
  sentence the rightToWork cue holds, or naming sponsorship, gives no
  work pattern. On every ad, 2,667 lines are requirements by D17, 1,314
  of them moved: 404 from the boilerplate (most under an applying or
  legal heading), 326 uncategorised, 293 from the benefits, 120 the
  role, 118 the summary, 46 the job's, 7 the details; and 9 are visa
  sponsorship offered, the benefits. The maintainer judged 40 of the
  moved lines: the 38 moved to the requirements all right; the 2 to
  the benefits both wrong, "the requirements for UK visa sponsorship",
  a requirement, and a warning against paying for a Certificate of
  Sponsorship, boilerplate. So the sponsorship cue now needs an offer
  ("sponsorship available", "we offer visa sponsorship"), not the words
  alone; meeting the requirements for sponsorship, and "Visa
  Sponsorship Available: No", are the right to work's. 7 lines moved
  besides, as a section's closing run, which the order step places
  again by its opening, now ends where a right-to-work line was:
  "Provide a minimum of two references…", the role, and 3 lines under
  "Additional Information" uncategorised. "Contract" in "eligible young
  people on the contract" is untouched: the cue doesn't hold there, and
  it's the ofTheJob cue's pattern for "contract," that reads it.
- **Statements of safeguarding and the right to work last in their
  chunk, on 2026-12-08,** the maintainer's choice: a search should find
  them, but they say less of the job than the rest of the section, so
  they come after it, and weigh least in the chunk's vector. Lines
  placed by D15 or D17 go at the end of their kind's chunk, in order.
- **82% corrected to 81%, on 2026-12-08.** Scored again for 2026-0040's
  step 7, the sieve with the classifier places 81% of the 214 test
  lines in six kinds, at step 11's commit (f7db7ab) as now, the
  header's lines 66%, not the 82% and 73% given above. Step 11's
  scoring gave the classifier's label to any line not of the six kinds,
  the title again among them; but the sieve leaves the title again out
  (D7), the title's own chunk embedding it, and the classifier never
  reads it. Four judged header lines are the title again ("Day Centre
  Support Worker", judged the summary). 81% is what the sieve does.
- **The default, on 2026-12-08.** With the classifier from Go
  (2026-0040, step 7), the sieve places the lines in `chunk`, `chunkd`,
  `view` and `pipeline run`; `-chunker` places them as before, to
  compare, and the pages show both. Its "Job" chunk is gone: the
  classifier places those lines, or without it they're the summary.
- **Outcome:** against Done when, the sieve and the chunker were
  compared on the same ads, on judged lines and on time, and the
  sieve, better wherever lines were judged, is the default: 81% of the
  test lines in six kinds with the classifier, against 59%; 63 of the
  maintainer's 91 disagreements right, against 20. It's slower, 6 m 26 s
  over every ad with the classifier against the chunker's 27.9 s (see
  2026-0040's record), and embeds 82.3% of the text, against 77.3%.
  The chunker's "Why join us" pitch rule, which the sieve lacks, and the
  lines where the two agree, unjudged, are left open; the role and the
  requirements split again is 2026-0080.

