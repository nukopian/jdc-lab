# 2026-0052. Facts of this job read in boilerplate

**Status:** shipped, unreleased

**Decisions:** D1 settled: facts read by their kind, sentence by
sentence, not by "this role". D2 settled: 40 facts gained off the
sample judged, 30 of them the job's. D3 settled: boilerplate sentences
only; the same cues elsewhere counted.

**Origin:** roadmap 2026-0052

**Started:** 2026-11-30, in e453bf2077e9e52f7af6c34e767bf2d917d177d3

**Finished:** 2026-11-30

## Decisions

- [x] **D1.** Which facts of a sentence found as boilerplate reach the
  details? Settled on 2026-11-30: by the kind of fact, sentence by
  sentence. The item proposed those of a sentence speaking of "this
  role", "this position" or "this advert", but of roadmap 2026-0033's
  120 judged texts holding a fact, that cue finds 6 of the 45 that
  state one of the job, and 14 that don't. By kind, on the same texts:
  every schedule is the job's (8 of 8); pay is, but for referral
  rewards and an advertiser's turnover (8 right, 16 wrong); hours
  aren't ("24 hours a day", "within 48 hours": 1 right, 5 wrong), nor
  a place (a registered address); and a work pattern is, but for an
  agency's notice ("acts as an employment agency for permanent
  recruitment and an employment business for the supply of temporary
  workers": 3 right, 29 wrong) and an agency's account of its range,
  which lists two kinds of contract or more. So: schedules always; pay
  unless the sentence speaks of referring, recommending, turnover or
  revenue; patterns unless it's an agency's notice or names two kinds
  of contract or more; hours and places never. Simulated on the judged
  texts, whole, it reads 44 texts' facts, 33 of them the job's, and
  misses 12; read sentence by sentence, as it will be, a notice's
  sentence no longer hides the job's beside it ("… acting as an
  Employment Business … This is a temporary position").
- [x] **D2.** How is it checked beyond the sample it was drawn from?
  Settled on 2026-11-30: of the sentences that gain a fact over the
  whole run, 40 not in the judged sample, drawn at random, judged by
  roadmap 2026-0033's rules, blind; accepted if at least 30 state a
  fact of the job.
- [x] **D3.** Only in boilerplate, or wherever facts are read? Settled
  on 2026-11-30: only in sentences found as boilerplate, as the item
  says; how often the same cues fire on facts read elsewhere is
  counted, and becomes an idea if it's common.

## The plan

**Serves:** metadata

**What:** read into the details the facts of a sentence found as
boilerplate where they're likely its job's, by D1's rule, not where an
agency describes itself.

**Why:** the chunker doesn't read the facts of a sentence found as
boilerplate in a section it embeds, so in 1,884 ads a fact never
reaches the details: 2,802 work patterns, 370 pay, 153 schedules. Most
are an agency's, rightly left out, but of 120 judged texts holding a
fact, 45 stated one of the job
([record](2026-0033-boilerplates-verdict-checked.md)).

**What's known:** in `chunk.Of`, a text found as boilerplate in an
embedded chunk is gathered before its facts are read; facts of the
sections about the employer (company, apply) aren't read anyway.

**Steps:**

1. Save the run before: `go run ./cmd/pipeline run claude/before-0052`.
2. Failing tests, in made-up text: a schedule, pay and a pattern of
   this job in a boilerplate sentence reach the details; a referral
   reward, a turnover, an agency's notice, an agency's range of
   contracts, "24 hours a day" and a registered address don't; and the
   boilerplate text stays out of the embedded chunks.
3. D1's rule in `internal/chunk`.
4. Run again; `pipeline compare` against the run before; count the
   facts gained, by kind, and the ads that gain one.
5. D3's count: how often the cues fire on facts read outside
   boilerplate.
6. D2's 40 judged, kept in the private data store.
7. PIPELINE.md's Chunking, the README's figures, and the CHANGELOG.

**Done when** such facts reach the details, with tests in made-up text
for this job's and an agency's; the facts gained are counted, and D2's
sample of them judged right; and PIPELINE.md's Chunking says how.

## What happened

- **Outcome:** met. `boilerplateFacts` and `ofThisJob` in
  `internal/chunk` read D1's facts of each sentence of a text found as
  boilerplate, in a section that isn't about the employer, into the
  details; `TestFactsOfThisJobInBoilerplate` holds a schedule, pay and
  a pattern of the job's, beside an agency's notice in the same
  paragraph, and turns down a referral reward, a turnover, an agency's
  notice and range, and "24 hours a day". Written first, it failed, as
  no fact was read. PIPELINE.md's "Facts in boilerplate" says how, and
  its Known gaps row is closed.
- **Measurements:** runs `claude/before-0052` and `claude/after-0052`:
  every stage unchanged, as the chunker isn't one. Every ad of the run
  chunked by `chunk -json`, built before and after: 1,409 ads gain
  2,226 facts in the details, by kind and value, 867 work patterns, 687
  schedules and 672 pay; 687 ads gain a kind they had none of (477 a
  pattern, 128 pay, 82 a schedule); the ads whose details list any fact
  go from 23,947 to 24,094 of 28,000. Some facts are listed in another
  wording, as the first an ad states is kept and a boilerplate sentence
  can come first ("full-time" for "Full-time"), and two ads that listed
  a value twice list it once.
- **D2:** 40 of the 320 distinct sentences, off the judged sample, that
  give an ad a fact it didn't have, drawn at random (seed 52), judged
  by roadmap 2026-0033's rules, blind: 33 state a fact of the job, so
  it's accepted. The 7: an agency describing itself ("a trusted and
  well-established temporary staffing agency", "Kings Permanent
  Recruitment …", whose name holds the word), a pattern's word used
  otherwise ("full-time students", "progression into permanent
  posts"), a rate in an agency's registration notice, and a pitch. The
  rule wasn't tuned on them, to keep them a check. Kept in the private
  data store.
- **D3:** outside boilerplate, the same cues would turn down 1,367 of
  15,682 work patterns read (8.7%) and 164 of 8,279 pay facts: idea
  2026-0063.
- **Change from the plan:** a test sentence short enough to be a line
  of facts goes to the details whatever it is, before boilerplate is
  asked, as before ("We offer £250 for every candidate you refer"), so
  the test's texts are sentences; that path is unchanged.
