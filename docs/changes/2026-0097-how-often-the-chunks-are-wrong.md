# 2026-0097. How often the chunks are wrong, measured

**Status:** shipped in v0.13.0

**Decisions:** D1 settled: both verdicts, embedding the headline. D2
settled: left-out lines sampled too. D3 settled: the maintainer judges
blind, the Claude judge beside. D4 settled: the classifier's cut picked
from the spread. D5 settled: one fixed run, at v0.12.0's code. D6
settled: what arises goes to Next, done or dropped before 2026-0061.
The second opinion dropped, judged right on 26 of 100.

**Origin:** roadmap 2026-0097

**Started:** 2026-12-11

**Finished:** 2026-12-11

## Decisions

- [x] **D1.** What counts as a line placed wrongly? Both verdicts, on
  2026-12-11: each sampled line is judged once for whether it should be
  embedded at all, and once for its kind, as
  [KINDS.md](../KINDS.md#six-kinds-for-the-sieve) has the six. Both
  rates are given; embedding is the headline, as an ad's embedded kinds
  make one text, so a line in the wrong embedded kind costs little
  today, but would if chunks were embedded on their own.
- [x] **D2.** Is what's left out sampled too? Yes, on 2026-12-11: about
  100 lines left out, boilerplate and uncategorised, beside the 100
  embedded, so the rate covers job text lost as well as text embedded
  that shouldn't be. The item's size stays M.
- [x] **D3.** Who judges? The maintainer, blind, on a judging page, as
  the item has it, on 2026-12-11; the Claude judge judges the same
  lines by the same rubric, so its agreement with the maintainer is
  known, for later rounds. The maintainer's verdicts are the rates.
- [x] **D4.** What is the classifier's "high confidence"? Picked from
  the spread, on 2026-12-11: it's asked of every prose line a heading
  placed in an embedded chunk first, the cut on its probability of
  boilerplate set where the count of lines above it levels off, and
  about 100 lines above the cut sampled blind for the maintainer. A
  fixed 0.9, or its likeliest kind alone, would be set before seeing
  what the model does.
- [x] **D5.** Which state is measured? One run at v0.12.0's code over
  the four samples, saved as `claude/2026-0097`, so every rate is of
  the same chunks, and a fix made during the item is measured against
  it, not mixed into it; on 2026-12-11, as rates of a moving target
  can't be weighed against a reading round's finds.
- [x] **D6.** What happens to what the rates turn up? Each fix or
  question the item gives rise to becomes an item in Next, and each is
  done or dropped before 2026-0061 starts; on 2026-12-11, at the
  maintainer's word, so the service is grown on chunks whose error is
  known and whose findings are cleared. 2026-0061 says so in a
  **Depends on:** line.

## The plan

**Serves:** embeddings

**What:** blind random samples of the chunks' lines and facts, judged
right or wrong as KINDS.md has them, the maintainer judging, so that
the share placed wrongly is known with its margin; then the
classifier's second opinion on the lines a heading placed, which it
never sees today.

**Why:** every reading of chunks so far has been by example, and each
finds a new template misplaced, a few hundred lines; without a rate,
no one can say whether that's a long tail or a crack, nor when reading
more stops paying. The wash-up of 2026-12-10 found eleven such things
in the 2026-12-01 sample's run, four of them in the facts. And the
employer's pitch under a job heading is a judgement of meaning, not a
shape: "At [Employer], we're looking for…" frames the job, "At
[Employer], we're committed to…" is the pitch, and each rule widened
for a new wording risks the job too; a few wordings alone cover some
600 embedded lines (2026-12-10).

**What's known:**

- At v0.12.0, over the four samples' 29,597 ads: 766,196 lines, 80.7%
  of tokens embedded in 205,055 chunks, and 83,519 facts listed.
- `cmd/lines -sieve` writes every line as the sieve places it, with its
  kind and the rule that placed it; `internal/judgepage` writes a page
  to judge lines blind, as `cmd/sievecheck` and the test set use; the
  Claude judge labels a batch of lines by a written rubric.
- The classifier is asked only of lines no rule placed, and job's lines
  with no kind; `classifier.Logits` gives every kind's logit, so a
  probability of boilerplate can be had for any line and its heading.
- The margin of 100 judged lines is wide: at 10% wrong, the 95% Wilson
  interval is about 5.5% to 17.4%. It says whether the error is a few
  percent or a fifth, which is what decides whether reading more pays.

**Steps:**

1. Save the run, at v0.12.0's code (D5): `go run ./cmd/pipeline run
   claude/2026-0097`, and its lines with `go run ./cmd/lines -sieve
   data/runs/claude/2026-0097/sieve-lines.jsonl`.
2. Draw three seeded random samples from it: about 100 embedded lines,
   100 lines left out (D2), and 100 facts, each fact with its line, its
   field and its value. A program draws them and writes a judging page
   for each, blind to the kind given, with `internal/judgepage`; a fact
   is judged right if it's the job's and its value is read rightly.
3. The maintainer judges each page (D3), each line for embedding and
   for kind (D1); the Claude judge judges the same lines from a rubric
   drawn from KINDS.md, and its agreement is counted.
4. The rates, each with its 95% interval, go into PIPELINE's What it
   measured, and the error-rate row of its Known gaps goes.
5. The classifier's second opinion (D4): asked of every prose line a
   heading placed in an embedded chunk; the spread of its probability
   of boilerplate; the cut; about 100 lines above it sampled blind, and
   judged as in step 3. If it's right, it overrules the heading for
   prose lines above the cut, and pitch rules stop being added; if not,
   it's retrained with the corrections first, or dropped.
6. Each fix or question that steps 3 and 5 turn up becomes an item in
   Next (D6).

**Done when** the share of embedded lines, of lines left out and of
facts placed wrongly is given with its margin in PIPELINE's What it
measured, so that a reading round's finds can be weighed against it;
and the classifier's second opinion is judged on its sample, and kept
or dropped.

## What happened

- **Step 1, the run saved,** on 2026-12-11, at 829a5b0, whose Go code
  is v0.12.0's: `go run ./cmd/pipeline run claude/2026-0097`, the four
  samples, 29,597 ads, in 17 s; then `go run ./cmd/lines -run
  data/runs/claude/2026-0097 -sieve
  data/runs/claude/2026-0097/sieve-lines.jsonl`, with the classifier and
  the learned headings, in 3 m 42 s. The plan's command lacked `-run`,
  without which `lines` reads `latest`. 766,196 lines of 29,240 ads, as
  at v0.12.0: the role 234,626, the requirements 223,024, the benefits
  128,471, the summary 88,523, the details 20,402, the boilerplate
  69,016 and the title again 2,134; none is left uncategorised, as the
  classifier places every line the rules leave. So the population to
  sample for D2's lines left out is the boilerplate and the title
  again, 71,150 lines. The facts aren't lines of their own here: step
  2 takes them from the chunks' details.
- **Step 2, the samples drawn,** on 2026-12-11, by a new program,
  `cmd/errorrate` (`internal/errorrate`), seed 20260097. Every ad
  chunked with `chunk -json` from the saved run, each ad once: 29,240
  ads, 80.7% embedded, 202,589 chunks, 82,506 facts and 1,574 ads with
  no summary. Those are v0.12.0's 205,055, 83,519 and 1,595 less the
  357 ads two samples share, which the release's figures counted twice
  (2,466 chunks, 1,013 facts, 21 ads), so the run is v0.12.0's to the
  unit; the samples count each ad once.
  - **Lines:** 100 of the 674,644 embedded (role 39, requirements 27,
    benefits 23, summary 11) and 100 of the 71,150 left out
    (boilerplate 96, the title again 4), mixed on one page, judged by
    kind, so that the page says nothing of the pool. The details' 20,402
    lines are in neither pool: their facts are drawn instead. One kind
    picked gives both of D1's verdicts, as KINDS.md says which kinds are
    embedded; a line that only says the title again, embedded or not, is
    noted as such when judged.
  - **Facts:** 100 of the 82,506 (pattern 39, pay 36, schedule 20,
    hours 4, location 1), each shown with the line it was read from,
    judged right, not the job's, or misread. On the first draw 22 had
    no line found: they were read from a field of the details, not a
    line, so the field ("salary: £33,155.89 basic salary per year") is
    shown instead, and every fact now has one.
  - **The pages:** `internal/judgepage` took only the kinds as choices;
    it now takes any, up to nine, its kinds page unchanged. Beside each
    page, what it shows, for the Claude judge, and a key of what the
    sieve did: `data/judgements/2026-0097-lines.html`, `-lines.jsonl`,
    `-lines-key.jsonl`, and the same for `-facts`.
- **Step 3, the facts judged,** on 2026-12-11. The maintainer: 95
  right, 5 misread, none not the job's: **5% wrong, 95% interval 2.2%
  to 11.2%** (Wilson). Four of the five are sums that aren't the job's
  own pay, which 2026-0090 meant to keep out: overtime earnings ("could
  earn you £3,000 more per year", one employer's line in two of its
  ads), a later rise ("increasing to £28,000 after 12 months"), a
  holiday-pay uplift ("£18.29 + £2.21 holiday pay"); the fifth, "temp"
  read as the job's pattern from an agency's account of itself, right
  only by inference.
  - **The Claude judge,** by `data/runs/claude/2026-0097/facts-rubric.md`:
    84 right, 9 misread, 7 not the job's. It agrees with the maintainer
    on right or wrong for 87 of 100. Of the 12 it calls wrong and the
    maintainer right, 11 are wrong by the values read, checked against
    the key: a period after the figure not read ("£12.71 per hour",
    "basic salary per year", a "Day Rate"), four times; hours per week
    or per day read as bare hours, twice; a range read as one end
    ("between £170 and £280 a day" as min 170; "between £50,000 and
    £60,000" as min 60,000); "realistic earnings with overtime" as
    on-target earnings; a project's value ("projects from £50k") and an
    overtime rate as the job's pay; and "permanent" said of the job only
    after a fixed term ends. The page showed the values in a line
    ("read as currency GBP, min 12.71"), where a missing period is easy
    to pass over. The rate stays the maintainer's (D3); these are
    findings for step 6, and say the rate is likely a floor.
- **Step 3, the lines judged,** on 2026-12-11, the maintainer blind on
  the mixed page, one line can't-tell (an empty line), and four lines
  noted as the title restated, which count as the title again, left out
  (all four were). Scored in six kinds against the key:

  | Pool | Lines in it | Embedding wrong | 95% interval | Kind wrong |
  | --- | ---: | ---: | ---: | ---: |
  | embedded | 674,644 | 10 of 99, 10% | 5.6% to 17.6% | 25 of 99 |
  | left out | 71,150 | 19 of 100, 19% | 12.5% to 27.8% | 19 of 100 |
  | every line, weighted by pool | 745,794 | 10.9% | 5.5% to 16.4% | |

  So about 68,000 lines are embedded that shouldn't be, and about
  13,500 of the job's lines are left out. The Claude judge, by
  `data/runs/claude/2026-0097/lines-rubric.md`, gives 9% and 29%, 10.9%
  weighted, and agrees with the maintainer on embedding for 173 of 200
  and on kind for 159; it calls more of the left out the job's, a perk
  or the employer's setting, where the maintainer judged them
  boilerplate.
  - **Embedded wrongly (10):** under a benefits heading, the employer's
    pitch or a call to apply ("Ready to Join Us?", "Join one of the
    UK's most established…", "Planned appointments instead of emergency
    responses"), 6; the employer's pitch about its facilities in the
    summary, and in the role, 2; a line only of terms, details, in the
    summary and the benefits ("40 hours per week, with core hours…",
    "£25 p/h"), 2, the second embedded by design (2026-0088).
  - **Left out wrongly (19):** under an applying heading (D8), who'd
    suit the job ("If you're an experienced HGV Technician… looking
    for…", desirable by KINDS.md) and a requirement, 6; the employer's
    setting under "About the School" or "About Us" ("Our school supports
    pupils with SEMH needs"), the summary by KINDS.md, 4; a recruiter's
    call to apply that says what and where, the summary by the
    maintainer, 1; a notice of what the candidate must have or pass (no
    criminal record, the Rehabilitation of Offenders Act exemption, drug
    and alcohol testing, a code of conduct with safeguarding, ability to
    be shown), a requirement as D15 has safeguarding, 5; perks the classifier called boilerplate ("Blue
    Light Card", "Discounted gym membership"), 2; a duty taken for a
    notice ("Supporting inclusive workplaces…"), 1.
  - **Kind wrong but rightly embedded (15):** the role and the summary
    told apart, 6; a line of the role or the requirements under a
    benefits heading, 5; the rest one each, 4.
- **Step 4, the rates in PIPELINE,** the same day: What it measured
  gives both pools and the facts with their margins, and Known gaps
  keeps the row for the classifier's second opinion alone.
- **Step 6, what it turned up, in Next,** on 2026-12-11, at the
  maintainer's word: 2026-0105, who'd suit the job under an applying
  heading; 2026-0106, the employer's setting under its "About" heading;
  2026-0107, notices of what the candidate must have or pass, as
  requirements; 2026-0108, the facts the grammars misread; and
  2026-0109, lines of other kinds under a benefits heading, after step
  5. Dropped: the two perks the classifier called boilerplate ("Blue
  Light Card", "Discounted gym membership"), 2 of the 19 left out
  wrongly, too few to act on alone; a later draw can raise them again.
  Step 5, the classifier's second opinion, is still to do.
- **Step 5, the classifier's second opinion,** on 2026-12-11. The run's
  lines now say which are a list's item (`sieve.Line.Item`, written by
  `cmd/lines` as `item`; the file rewritten, identical but for it), and
  `cmd/errorrate -second` asks the classifier of every line a known
  heading placed in an embedded chunk ("its heading", after any facts;
  not a learned heading's, from the classifier's own labels).
  - **Prose alone, as planned:** 87,422 lines in 2 m 46 s; its
    probability of boilerplate 0.9 or more for 1,266, 0.6 or more for
    1,873, below 0.1 for 82,334. But of the 7 lines in step 3's sample
    that a heading embedded wrongly, 6 were list items, never asked, and
    the one prose line ("Ready to Join Us?" under "What We Offer") had
    0.001: as planned, it would have caught none of them.
  - **Changes from the plan,** at the maintainer's word: list items
    asked too, and the cut at 0.6, where the count levels off (D4).
    487,164 lines in 12 m 43 s: 0.9 or more 2,480, 0.6 or more 4,130
    (2,257 of them items), below 0.1 473,622. 100 drawn above the cut,
    52 prose and 48 items: requirements 60, role 25, benefits 14,
    summary 1.
  - **Judging with context:** the maintainer noted that the pages show
    too little, and that a judge, the maintainer too, can be wrong. So
    this page shows each line among the three before and after it in its
    ad (`judgepage.Line.Label` names the context; a fact's says "Read
    from"), the Claude judge judges the same lines with the same
    context, and where the two differ, the line goes back to the
    maintainer with both verdicts before the result is scored.
  - **Judged:** the maintainer, blind, then the 21 lines the Claude
    judge differed on over embedding again, with both verdicts
    (`errorrate -review`): 13 moved to the judge's verdict, 8 stayed.
    The maintainer read the 13 again and kept them. Ten of the 13 were
    two sentences of one employer's, drawn 4 and 6 times, as the draw
    counts each line in each ad.
  - **The classifier's second opinion is right on 26 of 100** lines it
    calls boilerplate at 0.6 or more (18.4% to 35.4% at 95%): prose 21
    of 52, list items 5 of 48, 0.9 or more 16 of 58, 0.6 to 0.9 10 of
    42. Its confidence barely helps. Of the 74 it called wrongly, the
    maintainer judged 25 requirements, 19 benefits, and the rest the
    role, the responsibilities, the desirable and the summary, 7 to 9
    each. Overruling headings with it would leave out about three of
    the job's lines for each of boilerplate it caught.
  - **Dropped,** at the maintainer's word: it doesn't overrule a
    heading. Retraining on 100 corrections was the plan's other road,
    but they're too few to move it, and what it rightly catches, the
    pitch, inclusion statements and an agency's own lines under a job's
    heading, is what 2026-0109 and 2026-0107 aim at by rule. Why it
    errs isn't measured; likely, it learned on the lines no rule placed,
    where boilerplate is common, and reads only a line and its heading,
    so an employer speaking as "we" of the job reads as its pitch.
    `errorrate -second` stays, to measure again.
- **Outcome:** against Done when, met. The share of lines placed
  wrongly, either way, and of facts, are in PIPELINE's What it measured
  with their margins, so a reading round's finds can be weighed against
  them; and the classifier's second opinion was judged on its sample
  and dropped.
- **Changes from the plan:** steps 5 and 6 swapped, as the Next items
  didn't wait on the second opinion; the second opinion asked of list
  items too, at the maintainer's word; and a second look at the lines
  two judges differ on, as the pages show little and any judge can be
  wrong.
- **What's left:** 2026-0105 to 2026-0109 in Next, each done or dropped
  before 2026-0061; a fresh draw after them, with a new seed, to
  measure again.
- **Measured again at v0.13.0,** after its release, on a fresh draw
  (seed 2026121102), each line among the lines around it: 13.5% of lines
  on the wrong side (7.4% to 19.5%), no measurable change from 10.9%;
  facts 6% by the maintainer, about 16% by their lines. The maintainer
  kept his own verdict on 24 of the 41 lines the Claude judge differed
  on, so on lines its verdicts are a prompt, not a measure. See
  PIPELINE's What it measured, and roadmap 2026-0110 for the facts.

