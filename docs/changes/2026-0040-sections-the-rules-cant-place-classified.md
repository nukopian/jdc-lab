# 2026-0040. A small local classifier as a second step

Reshaped on 2026-12-04 from "Sections the rules can't place, classified
by their text", after roadmap 2026-0071's first round: the classifier
places what the rules flag as unsure, not only sections of no known
kind, and it's trained and run on the lab's own machines. The record
keeps its name.

**Status:** shipped, unreleased

**Started:** 2026-12-04, after 3bd357839f4c675341d76d8bb547cc4044d1e7b4

**Finished:** 2026-12-08

**Decisions:** D1 settled: the lines the rules flag, with their
heading. D2 settled: the rules' confident placements, the rounds'
findings and a local model's labels, each kind defined first. D3
settled: a few hundred flagged lines, never trained on, judged by the
maintainer. D4 settled: it must beat
the guess and a word-count classifier. D5 settled: the employer's prose
in scope, repeated text in general not. D6
settled: DistilBERT and bge-small both tried, the smaller kept unless
the larger wins. D7
settled: trained and first measured in Python, run from Go once it
earns its place. D8 settled: a small classifier, trained and run
locally. D9 settled: four flags, a sixth of an ad's lines. D10
settled: the review rounds check it, and "placed by" names it. D11
settled: a task listed under a role heading is a responsibility, and
either kind is ambiguous, not wrong, when scored. D12 settled: a kind
the model gives too seldom for 40 takes the rules' examples. D13
settled: bare pay is the details.

**Origin:** roadmap 2026-0040

**Depends on:** 2026-0036, since 2026-12-08; 2026-0079 before it, now done for this item

## Decisions

- [x] **D1.** What does the model classify? Each block, read with the
  block before it as a pair, so that a heading informs the text under
  it; the whole text of a section the rules can't place; or that
  section's heading alone. A block read with one neighbour loses the
  heading's scope, which the sections stage carries down to every block
  under it. Recommended: the text of sections the rules can't place,
  and the lines of a list with no heading, as the idea says, leaving
  the rules' structure as it is. Settled on 2026-12-04, in D9's terms,
  which widened the recommendation: each line the rules flag as unsure
  (D9's four flags), read with its section's heading as context, so the
  heading's scope, which the sections stage carries down, isn't lost;
  it says which kind the line is, into the kinds the rules use, and the
  rules' structure stays as it is.
- [x] **D2.** Where do its training labels come from? The rules'
  confident placements are plentiful but teach the rules' own mistakes,
  and only what the rules can already do; a language model's labels
  reach the rest but carry their own quirks. Recommended: both, with
  each kind's definition written down first, as
  [PIPELINE.md](../PIPELINE.md) gives it, and the language model's
  labels checked by sample before training. Labels that follow
  slightly different conventions do more harm than too few labels.
  Since 2026-12-04, by D8, no label comes from a hosted service: a
  language model that labels runs on the lab's own machines, or there's
  none. Since 2026-0071, each review round's findings are labelled
  examples too, the line, where it was and where it should be. Still
  open: the mix, rules' placements, findings, judged samples and a
  local language model's labels, and how many of each. Settled on
  2026-12-04, as recommended: each kind's definition is written down
  first, from PIPELINE.md's; the labels are the rules' placements of
  lines they don't flag (D9), the review rounds' findings, and, for the
  flagged lines, a language model's, run on the lab's own machines,
  checked by sample, 40 for each kind, before any trains it, at least 34
  of 40 right, as the lab's checks ask. Without a local model fit for
  it, the flagged lines' labels are the findings' alone. The mix is
  whatever these give, counted in this record before training.
- [x] **D3.** The judged test set: how many sections, chosen how, and
  judged by whom? It's never trained or tuned on. Recommended: one set
  of sections, a few hundred, shared with the cheaper ways in the
  roadmap's item (once idea 2026-0041), and chosen where those ways
  disagree most. Settled on 2026-12-04 but for who judges: in D1's
  terms, a few hundred flagged lines, from the ads held back by a hash
  of their IDs, across D9's four flags, chosen where the rules and the
  word-count classifier disagree most, with a share drawn at random so
  the set isn't only the hard cases; shared by every way measured, and
  never trained or tuned on. Still open: who judges. Its labels decide
  whether a model ships, so they shouldn't be another model's, a hosted
  one's least, which D8 rules out. Recommended: the maintainer, by hand,
  against judging rules written down first, the lines laid out for it;
  a few hundred lines is an hour or two. Settled on 2026-12-04, as
  recommended: the maintainer judges it by hand, so that no model's
  opinion is what a model is measured against.
- [x] **D4.** What must it beat? The guess, right for 39 to 43 in 50
  on text the rules couldn't place, and the word-count classifier of
  those cheaper ways, the cheapest model. Recommended: it's taken up
  only if it beats both on the judged set, as the lab prefers the
  cheapest accurate technique. Settled on 2026-12-04, as recommended:
  the rules' own placement of the flagged lines, the guess's among it,
  and a word-count classifier (naive Bayes or logistic regression on
  words and pairs of words, in Go), each scored on the same judged set;
  the classifier is taken up only where it beats both.
- [x] **D5.** Is boilerplate in scope? The same model could judge
  whether repeated text is boilerplate or an employer's own account of
  the role, which the verdict takes too often. Recommended: not until
  2026-0050 and 2026-0051 have fixed what rules can, and then as an
  item of its own if it's needed, which keeps this one within L.
  Since 2026-12-04: 2026-0050 has shipped and 2026-0051 was dropped,
  and 2026-0071's first round made the employer's prose boilerplate, but
  for its setting, which takes an account of what the employer does
  ("Nurseplus Care at Home provides … care to individuals in their own
  homes") with its pitch, as 2026-0053's rules couldn't tell them apart
  (22 of 40). Recommended now: the employer's prose in scope, a pitch
  or an account of what it does, as one of the questions the model
  answers; repeated text in general not. Settled on 2026-12-04, as
  recommended: the employer's prose, one of D9's flags, is placed by the
  model, its account of what it does with the summary, as a setting is,
  and its pitch as boilerplate; whether repeated text is boilerplate
  stays the index's, outside this item.
- [x] **D6.** Which base model? DistilBERT (about 66M parameters) is
  the usual small choice for fine-tuning; `BAAI/bge-small-en-v1.5`
  (about 33M) is already in the lab, smaller, and uses the same kind of
  WordPiece tokenizer. Recommended: try both, and keep the smaller
  unless the larger wins on the judged set. Settled on 2026-12-04, as
  recommended: both fine-tuned on the same labels and scored on the same
  judged set, and `bge-small` kept unless DistilBERT places clearly
  more lines right, as the smaller is quicker on a CPU and lighter to
  run from Go. Both are local, so D8 holds either way.
- [x] **D7.** Run from Python, offline, or from Go? A classifier
  returns a score for each kind, with no pooling, so from Go it needs
  only 2026-0036's tokenizer and ONNX Runtime, not all of 2026-0037.
  Recommended: offline in Python until it earns its place, then Go.
  Settled on 2026-12-04, as recommended, the end made plain: it's
  fine-tuned in Python, as only Python has the tools, exported to ONNX,
  and first measured offline in Python against the rules and the
  baselines on the judged set; once it beats them, it runs from Go,
  through ONNX Runtime, as the lab's ONNX demo does, in the chunker
  with the rules, its tokenizer in Go (2026-0036) held to Python's
  tokens and scores. 2026-0036 waits on that step, not on the item's
  start, so no Go is built before the model has shown it pays.

- [x] **D8.** Where is it trained and run? Settled on 2026-12-04: a
  small classifier, fine-tuned and run on the lab's own machines, as a
  second step after the rules; no ad goes to a hosted service, to label,
  train or use it, as the lab's question is to represent ads well
  without one.
- [x] **D9.** What do the rules flag as unsure, for it to place? The
  candidates: a section of no known kind, now guessed; the lines of a
  header block, atop the ad before its first sentence; the employer's
  prose (D5); a line placed by its wording alone. Recommended: those
  four, each flag counted first, so the model's share of an ad's lines
  is known before it's trained. Settled on 2026-12-04, as recommended,
  and counted over the latest run's 27,094 distinct ads, 743,555 lines,
  as chunked after 2026-0071's first round:

  | Flag | Lines | Share of lines | Ads |
  |---|---:|---:|---:|
  | A section of no known kind | 59,770 | 8.0% | 9,967 (37%) |
  | A header block's lines | 38,867 | 5.2% | 13,416 (50%) |
  | The employer's prose | 15,333 | 2.1% | 4,880 (18%) |
  | A line placed by its wording alone | 16,745 | 2.3% | 4,892 (18%) |
  | Any of them | 130,715 | 17.6% | 21,606 (80%) |

  The lines overlap a little, so the share is at most 17.6%: about a
  sixth of an ad's lines, in four ads of five. The header block's count
  is an upper bound too, as it holds lines the rules read with
  confidence, the title again, facts and places, which needn't be
  asked.
- [x] **D10.** How are its answers checked once it runs? Recommended:
  as the rules' are, by the review rounds (2026-0071): a chunk placed by
  it says so, as "placed by" says what placed every chunk, and its
  findings are labelled examples for the next training. Settled on
  2026-12-04, as recommended: a reader can always tell a line the model
  placed from one the rules did, and every finding on it is a labelled
  example for the next training, as the rounds already keep them.
- [x] **D11.** Is a task listed under a role heading ("The Role:",
  then "Carry out routine servicing") the role, or a responsibility?
  KINDS.md makes it a responsibility, "Carry out planned maintenance"
  being its own example, and the rules do; the maintainer judged 36 of
  39 such lines in the test set the role, against KINDS.md as written,
  and 3 responsibilities. Both are embedded, so it decides only which
  chunk they're in. Raised on 2026-12-04, from the test set's scores.
  Until it's settled, the wording rule is left as it is, and the
  wording flag's score (34%) means little. Recommended: a
  responsibility, as KINDS.md says, with the case added to its hard
  cases, so every judge and labeller gives the same answer; and, in
  scoring, role or responsibilities for such a line is ambiguous, not
  wrong, counted apart, as both are embedded and only the chunk
  differs. Settled on 2026-12-04, as recommended, the maintainer
  finding such lines sometimes ambiguous: the rules are unchanged.
- [x] **D12.** How is a kind the model seldom gives checked? Of D2's
  1,000 lines, Qwen3.5 4B labelled 10 desirable, so D2's 40 can't be
  drawn, and 34 of 40 can't be met. Raised on 2026-12-07, when D2's
  sample was labelled. The other seven kinds can be judged meanwhile.
  Settled on 2026-12-07, after D2's check, which judged 8 of the 10
  right: such a kind is treated as one that fails, its examples taken
  from the rules' confident placements and the rounds' findings, not
  the model; the cheapest way, needing no more labelling or judging.
- [x] **D13.** Is a line of bare pay ("Salary £50K", "£13.45 per
  hour") the details or the benefits? KINDS.md makes it the details,
  a term to filter on ("£14.00 per hour", details), and the rules and
  Qwen agree; the maintainer judged 4 such lines the benefits in D2's
  check. It decides whether pay is embedded with the benefits, and
  how such lines are scored. Raised on 2026-12-07, from D2's check.
  Recommended: the details, as KINDS.md says, pay being read as a
  fact either way, with the case added to its hard cases. Settled on
  2026-12-07, as recommended: the four lines count as right in D2's
  check. Pay with perks named beside it ("Up to £34,000 + £4,800 Car
  Allowance + Fuel Card") stays the benefits, as judged. The case is in
  KINDS.md's hard cases, so the labeller's prompt carries it from now
  on; the labels judged came from the prompt before.

## Before it was reshaped

The roadmap's entry, as it stood on 2026-12-04, word for word:

> A small classifier, trained on the sections the rules already place,
> reads the text under a heading of no known kind, and the lines of a
> list with no heading, and says which kind it is, where it's confident;
> the guess still decides the rest. It has to beat the guess's 39 to 43
> in 50, on text the rules couldn't place. Run from Go, it needs
> 2026-0036 to 2026-0038; used offline, to suggest phrases for
> `headings.txt`, it needs none of them.
>
> One way to build it: fine-tune a small encoder, such as DistilBERT, to
> classify text, trained on what the rules place with confidence and on
> a language model's labels for what they can't, and scored on text
> judged by hand that it never trains on. Exported to ONNX and quantised
> to int8, a model that size typically reads a block in a few
> milliseconds on a CPU. The same model might also tell boilerplate from
> an employer's own account of the role, which the verdict takes too
> often (2026-0050). Its open questions are in its
> [record](docs/changes/2026-0040-sections-the-rules-cant-place-classified.md).
>
> Roadmap 2026-0053 kept a company's setting where it says what the place
> is, whom it serves by age, or its size, but not where it says what the
> place does ("we provide specialist education for learners who need
> …"), which the same words as a pitch can't tell apart: a classifier
> could, and the 80 company texts judged for 2026-0053, settings and
> pitches, with 2026-0033's 54, are a first labelled set for it.
>
> The offline use has had a first try, `python/bin/heading_suggest.py`:
> on the three samples together, `BAAI/bge-small-en-v1.5` embeds 13,303
> mapped headings and 9,638 unmapped ones in under a minute, and each
> unmapped heading's ten nearest mapped ones vote for its kind. The vote
> gives back the rules' own kind for 85% of mapped headings, and 99% of
> those with nine-tenths of the vote or more, but that flatters it, as their neighbours
> share the phrases the rules matched. Read by eye, 32 of 40 unmapped
> headings with nine-tenths of the vote were given the kind a reader would:
> missing phrases ("what do you need", "to be considered you must",
> "caring and investing in you") and pay, places and hours read as
> headings. The misses are names of advertisers, slogans, job titles and
> codes, given a kind with as much confidence, after a mapped heading
> with the same name and a phrase ("why" and the name). Its suggestions
> are worth reading; applied as they stand, they'd be no better than the
> guess. Next: leave out headings that are mostly a name, and let a weak
> nearest neighbour say no kind. `BAAI/bge-base-en-v1.5` took three times
> as long and agreed on 71% of unmapped headings, for no clear gain. A
> section's text, not its heading, is still the part to classify.
>
> Cheaper ways to place what the rules can't come first, as baselines to
> beat or evidence to add (they were idea 2026-0041), each learning
> from the rules' own labels, most promising first. Each taken up becomes
> an item of its own, so that this one stays within L:
>
> - **Openings mined by kind:** count the first two to four words of the
>   lines in placed sections, and rank each opening by how often it
>   occurs and how consistently it belongs to one kind, to suggest
>   entries for `openings.txt`, as `heading_suggest.py` does for
>   `headings.txt`.
> - **Word counts, not embeddings:** a naive Bayes or logistic regression
>   classifier on words and pairs of words (TF-IDF), in Go: the baseline
>   any model has to beat.
> - **Place in the ad:** sections come in a fairly fixed order, so a
>   sequence model (an HMM, decoded with Viterbi) can place an unmapped
>   section by the kinds around it.
> - **Static embeddings:** a model distilled into a table of token
>   vectors (Model2Vec's `minishlab/potion-base-8M`), embedding by lookup
>   and average, without ONNX Runtime; one for the fair test (2026-0009).
> - **Names found before embedding:** a capitalised run found in mapped
>   headings such as "Why X" and "About X", or across an advertiser's
>   ads, left out or stripped, to stop `heading_suggest.py` giving names
>   a kind.
> - **Taxonomy hits as evidence:** many skills in a section point to
>   requirements (2026-0030), benefit words to benefits.
> - **Facts as evidence:** pay in a sentence, beside holidays or a
>   pension, points to benefits, and perks are among the guess's
>   misses; hours and patterns point to the role. Pay alone is
>   weak, as ads open with it too, so first count, in placed sections,
>   which kind each fact in a sentence sits in, and how many unmapped
>   sections have one. A fact that is mostly one kind's becomes evidence
>   in the guess, as openings are; one that isn't is a clue for place in
>   the ad.
> - **A judged set of sections:** sections judged by hand, chosen where
>   the ways above disagree most, to measure any of them on text the
>   rules couldn't place.

## The plan

**Serves:** structure

**What:** after the rules, a small classifier places the lines they
flag as unsure (D9), each read with its section's heading (D1), into
the kinds the rules use; trained and run on the lab's own machines
(D8), first in Python, then from Go once it pays (D7).

**Why:** roadmap 2026-0071's first round found the rules' returns
falling, and what's left a matter of judgement, which rules did badly
at (2026-0053's 22 of 40).

**What's known:** D1 to D10, above; the four flags' counts (D9); the
first round's findings as labelled examples; the judged samples in the
data store; `BAAI/bge-small-en-v1.5` already in the lab, with an ONNX
demo held to the same scores in Go, Python and Perl.

**Steps:**

1. Write down what each kind of line is, for labelling and judging
   alike, from PIPELINE.md's kinds and the round's findings:
   `docs/KINDS.md`.
2. Write the test set's judging rules from them, draw the test set (D3)
   from the held-back ads, and lay it out; the maintainer judges it.
3. Flag the lines (D9) in the chunker, so each flagged line and its
   heading can be written out, for labelling and for the test set.
4. Gather the training labels (D2): the rules' placements of lines
   they don't flag, the findings, and a local language model's labels
   for flagged lines, checked 40 a kind; count the mix here.
5. The baselines (D4): the rules' own placement and a word-count
   classifier, scored on the test set.
6. Fine-tune `bge-small` and DistilBERT (D6) in Python, export to ONNX,
   and score them on the test set.
7. If one beats both baselines: run it from Go, which needs 2026-0036
   first (D7); if not, say by how much it falls short.

**Done when** the classifier places the flagged lines better than the
rules and the word-count classifier on the judged test set, or this
record says by how much it falls short.

## What happened

- **Step 1, on 2026-12-04:** [KINDS.md](../KINDS.md) says what each of
  eight kinds of line is, a question to ask of a line, what it holds and
  what it doesn't, with made-up examples; how the hard cases of
  2026-0071's first round are placed; and, for a line of two kinds, its
  main point, then an order, boilerplate only if nothing in it is about
  the job, as 2026-0050 has it.
- **The order changed,** on 2026-12-04: the test set is drawn where the
  rules and the word-count classifier disagree (D3), so it needs the
  flags (step 3) and the classifier (step 5) first. So: the judging
  rules (step 2's first half), the flags, the word-count classifier,
  then the test set drawn and laid out.
- **The judging rules,** in the data store's
  `judgements/2026-0040-judging.md`: one of KINDS.md's eight for each
  line, or "can't tell", counted and left out of the scores; read with
  its title and heading only, not what the rules or the classifier made
  of it; KINDS.md's hard cases as written, a disagreement noted for the
  next set.
- **Step 3, the flags:** `chunk.Lines`, held by `TestLines`, gives every
  line of text with its heading, the rules' kind and its flag, the first
  of D9's four that fits; `cmd/lines` writes them for a run, and marks
  the held-back ads. Over the latest run: 758,299 lines of 29,240 ads,
  101,223 flagged, 13.3%, below D9's count of 17.6% once each line has
  one flag.
- **Step 5's baseline,** early: `internal/wordcount`, naive Bayes on a
  line's words, pairs of words and its heading's words, trained on the
  325,676 unflagged lines of the ads not held back; it agrees with the
  rules on 83.3% of the held-back ads' unflagged lines. On their flagged
  lines it disagrees with the rules on 50% (unmapped), 44% (header),
  55% (employer) and 21% (wording).
- **The test set,** drawn by `cmd/testset`, seed 4001: for each flag, 50
  lines where the two disagree and 25 at random, 300 in all, in
  `judgements/2026-0040-test-lines.jsonl`, with a page to judge them on,
  `2026-0040-test.html`, offline, showing a line with only its ad's title
  and heading. Waiting on the maintainer's judgement.
- **D3's size, changed on 2026-12-04, the maintainer's choice:** 300
  lines drawn, the first 200 judged, 50 for each flag. A paired
  comparison of the classifier, the rules and the word-count classifier
  on the same lines is sharper than one accuracy alone, whose margin is
  about 7 points a side at 200. After 100 had been judged, the page was
  reordered so its lines 101 to 200 bring each flag to 50, each flag's
  lines in the order drawn; judgements are kept by line, so none was
  lost.
- **Two gaps in KINDS.md, from the judging notes,** to close before the
  next test set, not this one: a line of mixed terms, a place and pay
  ("Swansea - £172.98 per day"), which KINDS.md makes details, was left
  as can't tell, so it should say a mix of terms is details still; and a
  line that only labels what follows ("Ideal Recruit", over the
  candidate), which KINDS.md doesn't place, was judged the kind it heads,
  which it should say.
- **The test set's scores, on 2026-12-04:** the maintainer judged 214
  lines, the first 200 and 14 more, 16 as can't tell. Each flag's
  lines weighted back to all the held-back lines, by whether the rules
  and the word-count classifier agreed when the line was drawn: the
  rules 37% (unmapped), 50% (header), 78% (employer), 34% (wording),
  44% in all; the word-count classifier 46%, 47%, 58%, 47%, 48% in all,
  a margin of some 13 points a side for each flag. On 41 lines where
  they disagree, neither is right.
- **The header's misses were rules' work,** so fixed by rules, as the
  lab prefers: short lines atop the ad, before its first sentence,
  that name places or state a term the facts read, are details (909
  lines in 823 ads); the rules then place 72% of the header's lines
  rightly, the word-count classifier 47%, and the embedded share moves
  by 0.05 points. `Lines` had also counted a line made the job's
  location as boilerplate, its text being only a field's value; it's
  details. A line the ad gives twice, atop it and among the benefits,
  takes one kind in `Lines`, the first chunk's: a few dozen lines.
- **The wording's misses are a question of the definition** (D11), not
  of the rules: 39 of them are tasks listed under a role heading,
  which the maintainer judged the role. The employer's are mostly the
  employer saying what it does, judged the summary (9) or the role (6),
  which the rules give the boilerplate; and the unmapped lines' go
  every way, with no one cheap fix: there a classifier would earn its
  place, measured against the rules as they now stand.
- **D11 settled,** a task under a role heading a responsibility, and
  role or responsibilities for one ambiguous when scored: 35 of the
  test set's lines are so. Counted so, the rules place 81% of the
  wording flag's lines rightly, and so does the word-count classifier;
  54% and 53% of all the flagged lines.
- **Step 4 begun, on 2026-12-04:** `python/bin/label_lines.py` asks a
  local model for a line's kind, giving it KINDS.md whole. The
  candidates, checked for licence and size on Hugging Face: Gemma 4 E2B
  (Apache 2.0, 10.2 GB), first; Qwen3.5 4B (Apache 2.0, 9.3 GB), a second family, next; both
  load with the venv's transformers, and neither needs a tool
  installed. Llama 3.2 and Gemma 3 were left out, being gated and under
  their makers' own terms. D2's sample: 1,000 flagged lines of the ads
  not held back, drawn with seed 4002, from which 40 of each kind the
  model gives are to be judged. The model is to be run once over the
  214 judged test lines too, its prompt fixed beforehand and not tuned
  on them.
- **Step 4, the models tried, on 2026-12-07.** Both load with the
  venv's `transformers` as `AutoModelForCausalLM`, once the labeller
  moves the model with `.to()` rather than `device_map`, which needs
  the `accelerate` package. Every prompt opens with KINDS.md, so the
  model reads it once and starts each line from a copy of that cache:
  the same labels on 30 lines run both ways with Gemma and 6 with Qwen,
  in 4.2 s a line, not 12.2 s, for Gemma, and 3.3 s, not 32 s, for Qwen
  (1.2 s on D2's sample, with less else running). On the 214 judged
  test lines, the prompt as fixed on 2026-12-04, scored as the rules'
  are, weighted by flag:

  | | Rules | Word-count | Gemma 4 E2B | Qwen3.5 4B |
  |---|---|---|---|---|
  | unmapped | 37% | 46% | 59% | 69% |
  | header | 72% | 47% | 61% | 63% |
  | employer | 78% | 58% | 70% | 81% |
  | wording | 34% | 47% | 46% | 52% |
  | wording, with D11 | 81% | 81% | 83% | 83% |
  | all | 47% | 48% | 59% | 68% |
  | all, with D11 | 54% | 53% | 64% | 73% |

  Qwen is better on every flag, though the rules still place the
  header's lines best; the two models agree on 176 of the 214 lines.
  Both miss the same lines most: lines judged the role they call
  responsibilities (32 each, D11's lines, so not counted wrong with
  it), and the summary, of which Qwen gets 13 of 36 right; Qwen gets the
  benefits 5 of 7 (Gemma 1) and boilerplate 42 of 54 (Gemma 35). Qwen
  labelled D2's 1,000 lines: 288 boilerplate, 227 responsibilities,
  192 details, 78 summary, 71 role, 69 requirements, 65 benefits and
  10 desirable, every answer a kind. `cmd/labelcheck` drew 40 of each,
  all 10 desirable (D12), with seed 4003, 290 lines, and laid them out
  to judge, the label shown; they're in the data store's
  `judgements/`, waiting on the maintainer.
- **D2's check of Qwen3.5 4B's labels, on 2026-12-07.** The maintainer
  judged the 290 lines drawn, the label shown: 227 right, 59 wrong and
  4 can't tell. Of each kind, right of 40, with D11's lines (a role or
  responsibility under a role heading, labelled the other) counted
  apart:

  | Label | Right | With D11 | Judged instead, when wrong |
  |---|---|---|---|
  | summary | 38 | 38 | boilerplate 1, role 1 |
  | role | 33 | 39 | responsibilities 6, requirements 1 |
  | responsibilities | 35 | 38 | role 3, requirements 2 |
  | requirements | 36 | 36 | desirable 2, summary 2 |
  | boilerplate | 33 | 33 | summary 3, requirements 2, role 1; 1 can't tell |
  | benefits | 28 | 28 | role 7, boilerplate 5 |
  | details | 16 | 16 | summary 6, benefits 5, requirements 3, desirable 3, boilerplate 2, role 2; 3 can't tell |
  | desirable | 8 of 10 | 8 of 10 | requirements 2 |

  Four kinds pass D2's bar of 34 of 40: the summary, the requirements,
  and the role and the responsibilities with D11. Boilerplate misses by
  one. The benefits fail on the opportunity a job offers, judged the
  role (7), and on promises too vague to be perks, judged boilerplate
  (5). The details fail most, on short lines that aren't terms: a
  subject, a skill, a trade, a heading-like phrase. Four of their
  misses are bare pay ("Salary £50K", "£13.45 per hour") judged the
  benefits, where KINDS.md makes them details: by D13 they're right,
  and the details still fail, 20 of 40. So, by D2,
  the classifier takes Qwen's labels for the four kinds that pass, and
  its other kinds' examples from the rules' confident placements and
  the rounds' findings; by D12, the desirable's too, whatever its 8
  of 10.

  Weighted by how often Qwen gave each label in the 1,000, and with
  D13's four lines right, it places 79% of the flagged lines rightly,
  82% with D11, against 73% on the test lines. The other models were run on the same 290 (`--mlx` for
  the two quantised to 4 bits), and the rules' kinds scored too, in the
  same way:

  | | Rules | Qwen3.5 2B | Gemma 4 E2B | Gemma 4 E4B | Qwen3.5 9B | Qwen3.5 4B |
  |---|---|---|---|---|---|---|
  | right | 53% | 65% | 69% | 69% | 74% | 79% |
  | with D11 | 56% | 67% | 72% | 73% | 76% | 82% |

  These favour Qwen3.5 4B: the lines were drawn by its labels, and
  judged with them shown. Even so, the larger models do no better than
  it: Gemma's E4B no better than its E2B, and Qwen's 9B at 4 bits
  below its 4B at full precision. The judgements are in the data
  store, as `judgements/2026-0040-d2.jsonl`.
- **The other models on the test lines, on 2026-12-07.** D2's check
  drew its lines by Qwen3.5 4B's labels, so the three other models
  downloaded were run on the 214 judged test lines too, with KINDS.md
  as the first two read it, before D13's row:

  | | Rules | Word-count | Gemma 4 E2B | Gemma 4 E4B | Qwen3.5 2B | Qwen3.5 4B | Qwen3.5 9B |
  |---|---|---|---|---|---|---|---|
  | unmapped | 37% | 46% | 59% | 62% | 63% | 69% | 54% |
  | header | 72% | 47% | 61% | 64% | 49% | 63% | 57% |
  | employer | 78% | 58% | 70% | 78% | 81% | 81% | 83% |
  | wording | 34% | 47% | 46% | 57% | 52% | 52% | 37% |
  | wording, with D11 | 81% | 81% | 83% | 83% | 80% | 83% | 83% |
  | all | 47% | 48% | 59% | 64% | 63% | 68% | 56% |
  | all, with D11 | 54% | 53% | 64% | 68% | 67% | 73% | 63% |

  Qwen3.5 4B stays the best, so its labels are the ones kept. Gemma 4
  E4B and Qwen3.5 9B are quantised to 4 bits and run with `--mlx`, at
  0.28 s and 0.73 s a line, Qwen3.5 2B at 0.53 s. The 9B does worse
  than the 2B, calling more of the wording's tasks the role. With
  KINDS.md as it is now, D13's row added, Gemma 4 E4B scores 67% and
  71% with D11, 3 points more: a single line of the definitions moves
  a model that much, so a prompt change is rescored before it's
  trusted.
- **Step 4, the training labels, begun on 2026-12-07.** Qwen3.5 4B at
  4 bits under MLX, 2.9 GB, places 71% of the test lines with D11, 65%
  without, against the full model's 73% and 68%, and gives the same
  label on 202 of 214, at 0.40 s a line, not 1.2 s. Being faster
  doesn't make up for labels D2 didn't check, so the full model labels
  the training lines. Rerun with D13's row in KINDS.md, it scores the
  same, 73% and 68%, 211 of 214 labels unchanged, so the labels from
  before and after the row are used together. Of the 49,542 flagged
  lines of ads not held back, beyond D2's 1,000, it labels 9,000, then
  20,000, then as many of the rest as it can by 08:45 on 2026-12-08,
  all in one draw with seed 4004, about 40,000 in all, so that
  training on fewer and more of them can show whether more labels pay.
- **The training set's mix,** chosen here, and counted once the labels
  are in. `cmd/trainset` takes up to 5,000 of each kind of the lines
  the rules place without a flag, of 326,000: enough of every kind,
  without the most common, requirements and responsibilities, drowning
  the rest. Of the flagged lines, it takes the model's label where it's
  one of the four kinds that passed D2, and the judged kind of the 290
  D2 judged, but for the 4 judged can't tell, whatever the model said.
  The review rounds' findings are left out: 14 so far, mostly of facts
  misread, not of a line's kind. No line of a held-back ad is taken,
  and the lines of a tenth of the other ads are kept aside, as val, to
  pick the best pass of training by. On D2's 1,000 labels alone, it
  takes 40,000 of the rules' lines, 285 of the model's and 286 judged.
  A risk to watch when it's scored: the flagged lines' examples are of
  four kinds only, so the classifier may learn that a line that looks
  unsure is one of those four.
- **Step 6 made ready.** `python/bin/train_classifier.py` fine-tunes an
  encoder with a head for the eight kinds, reading a line with its
  heading as a pair (D1), in a plain PyTorch loop, as transformers'
  Trainer needs the `accelerate` package; it keeps the pass that places
  the most of val rightly, then places the test lines, to be scored as
  the language models were. Tried on 200 and 100 examples on the CPU,
  with bge-small and DistilBERT (`distilbert-base-uncased`, 263 MB,
  downloaded), it runs end to end. It trains once the labelling is
  done, as both want the GPU. Three programs wrote JSON lines with a
  copy of the same function each, and a fourth would have made it four,
  so `internal/jsonl` now reads and writes them.
- **Step 4 done, on 2026-12-08.** Overnight, Qwen3.5 4B labelled 41,829
  flagged lines, of 9,274 ads, at 1.1 s a line on the GPU: the 9,000,
  the 20,000, and 12,829 of the rest before 08:45. With D2's 1,000, the
  training set is 40,000 of the rules' lines, 5,000 of each kind;
  19,305 of the model's, 9,736 responsibilities, 3,467 summary, 3,063
  requirements and 3,039 role; and 286 judged. 6,274 of them, of a
  tenth of the ads, are val.
- **Step 6, both trained and scored, on 2026-12-08.** Three passes each,
  batches of 32, a learning rate of 5e-5, on the laptop's GPU:
  bge-small in 27 minutes, DistilBERT in 50. Each places 93.5% and
  93.4% of val rightly after the third pass, but val is mostly the
  rules' own lines, so that mostly says how well each learned the
  rules. On the test lines, with the rules' and the models' figures
  from before:

  | | all flags | with D11 |
  |---|---|---|
  | rules | 47% | 54% |
  | word-count | 48% | 53% |
  | DistilBERT (66M parameters) | 56% | 62% |
  | **bge-small (33M)** | **58%** | **65%** |
  | Qwen3.5 4B | 68% | 73% |

  bge-small beats both baselines, by 11 and 12 points with D11, so the
  Done when is met in Python; DistilBERT places fewer, so bge-small is
  kept (D6). Neither is exported to ONNX yet, the rest of step 6.
- **Its gain is all on one flag.** By flag, with D11, weighted as the
  rest are:

  | flag | lines | rules | bge-small | Qwen3.5 4B |
  |---|---|---|---|---|
  | unmapped | 30,097 | 37% | 68% | 69% |
  | employer | 8,312 | 78% | 56% | 81% |
  | wording | 7,572 | 81% | 77% | 83% |
  | header | 4,700 | 72% | 45% | 63% |

  On text under no known heading it matches the language model it
  learned from; elsewhere the rules do as well or better. The classifier
  for the unmapped lines alone, the rules for the rest, would place
  about 72% with D11; but that's chosen from the test set's scores,
  against D3, on 51 to 57 lines a flag, so it's a guess to be tried on
  val, not a result.
- **The risk the mix named came true.** Of the 198 test lines judged a
  kind, bge-small calls 76 the summary, where 36 are, and 22 boilerplate,
  where 54 are; it places 22 of 54 boilerplate lines, 8 of 23 details
  and none of 7 benefits rightly. Those kinds' examples are all the
  rules' confident placements, which look unlike a flagged line, so an
  unsure-looking line is taken for one of the four kinds the model's
  labels cover. Flagged examples of the other four, judged or labelled
  by a model that passes D2 for them, are what would fix it.
- **Speed, on 2026-12-08,** on the laptop's CPU, quiet: bge-small places
  172 lines a second on four threads, 5.8 ms each, and 109 on one;
  DistilBERT 108 on four. 5,000 flagged lines were timed in PyTorch and
  scaled up. Over the 29,239 ads, the chunker takes 28 s, 1 ms an ad;
  bge-small on all 101,223 flagged lines would take about 10 minutes,
  20 ms an ad, and on the 59,926 unmapped ones about 6, 12 ms an ad;
  Qwen3.5 4B, about 31 hours. So the classifier adds to the rules, on
  the lines they flag; it can't stand in for them, and on the lines
  they're sure of it only learned to copy them. Through ONNX Runtime,
  quantised, it should be quicker, not yet measured. The chunker's own
  time had grown from 16 s to 28 s since 2026-11-30, found while timing
  this: roadmap 2026-0077.
- **The learning curve, on 2026-12-08:** bge-small trained as before,
  the same seed, the same 40,000 of the rules' lines and 286 judged, on
  the first 9,000 and 29,000 of the model's labels, from the one draw:

  | model's labels | kept | all flags | with D11 | unmapped |
  |---|---|---|---|---|
  | 9,000 | 4,398 | 56% | 63% | 65% |
  | 29,000 | 13,465 | 58% | 65% | 68% |
  | 41,829 | 19,305 | 58% | 65% | 68% |

  It's flat past 29,000, and 9,000 come within 2 points, about the
  noise of 214 lines. More of this model's labels won't move it: what
  limits it is the labels' kinds and quality, not their number. Val
  differs with the set, so the runs are compared on the test lines
  alone.
- **Six kinds, and a sieve, on 2026-12-08.** With the role taking in
  the responsibilities and the requirements the desirable, the test
  lines score 74% for bge-small, 79% for Qwen and 59% for the rules,
  without retraining. That, and the order of an ad's sections, led to
  [roadmap 2026-0079](2026-0079-a-sieve-beside-the-chunker.md), a sieve
  beside the chunker, where the classifier would place what order
  leaves unsure, in six kinds; step 7 waits on its decisions, so as not
  to build the classifier into a chunker about to change.
- **Back to Next, on 2026-12-08,** after 2026-0079, which it now
  depends on: what's left waits on that item's decisions.
- **Left:** the classifier for the unmapped lines alone, chosen on val; flagged
  examples of the four kinds it misses; the ONNX export; then step 7.
- **Back to Now, on 2026-12-08,** for step 7, as the maintainer chose:
  the sieve (2026-0079) is to be the default once this classifier runs
  from Go. With the sieve, bge-small in six kinds places 82% of the test
  lines in six kinds. Step 7 needs the model exported to ONNX, which
  step 6 left, and its tokenizer in Go (2026-0036, taken up with it).
- **Two additions to step 7, on 2026-12-08,** from the maintainer's
  look at ad 225669248, whose "Job" chunk held only "Only candidates
  with permanent, unrestricted UK working rights will be considered",
  a requirement. "Job" is the sieve's holding kind (2026-0079's D4):
  a line with one of the job's facts that no later step gave a kind,
  kept from boilerplate by the fact, but outside the six kinds; 11,143
  lines of the run. In the comparison the classifier read only the
  uncategorised lines, so these never reached it.
  - The classifier reads the "Job" lines too, as well as the
    uncategorised ones: their facts still keep them from boilerplate,
    and the classifier gives them one of the six kinds, so no line
    ships as "job". The step's figures count them.
  - "Permanent" counts as a work pattern only when it's said of the
    job, with the grammars' ofTheJob cue as "contract" has it: here it
    was said of the right to work. Of the "Job" lines, 84 speak of
    eligibility, visas, sponsorship or the right to work; some, such
    as "eligible young people on the contract", are the same mistake
    with "contract", which the cue is to be checked against too.
- **Step 7 begun, on 2026-12-08.** `sieve.Options.Classify` takes the
  classifier (`classifier.Classifier.Ranked`, each line's kinds the
  likeliest first), and places with it the lines no step placed and the
  "Job" lines, as the maintainer added; a "Job" line the classifier
  calls boilerplate takes its next likeliest kind, as its facts are the
  job's (D4 of 2026-0079). That rule was checked, not assumed: of the
  11,097 "Job" lines, the classifier calls 1,491 boilerplate, and a
  sample of 25 were nearly all a large employer's own pay and hours
  ("A competitive base salary of £40,170, with on-target earnings of up
  to £52,000"), repeated across its ads, which is likely what taught it;
  the one right was "Pay in line with the Agency Worker Regulations…
  paid equally to a permanent employee", whose "permanent" is a false
  fact. `-classify` on `cmd/lines` and `chunk`. On the 214 test lines in
  six kinds, Go's kinds are Python's on 299 of 300 lines, that AWR line
  the difference, 81% either way, unmapped 85% against 83%. (The record
  of 2026-0079 gives 82% after its step 11; scored now, the same way,
  it's 81%, before D17 as after: traced below.) Over every ad,
  `lines -sieve -classify` took 9 m 43 s, the classifier asked an ad at
  a time, a few lines a batch; all the leftover lines at once, sorted,
  took 5 m 50 s, so a run should gather them across ads.
  D17's cues (2026-0079) were built with it, and judged.
- **Can the sieve place them itself? On 2026-12-08,** the maintainer
  asked. The job's lines, yes: the classifier puts 87% of them in the
  summary, so without it they're the summary (`placeJobLines`). Scored
  on the test lines it's 79% of all six kinds against the classifier's
  81%, unmapped 81% against 85%: the classifier rightly finds the AWR
  line boilerplate and two lines of pay terms ("c. £225,000 per annum +
  Executive Car + Bonus + Benefits") the details, which a rule for a
  short line of pay can't match (at 8 words or fewer, 26% of such lines
  are the details in its labels). So both, the maintainer's choice: the
  classifier places them when it runs, the rule when it doesn't. The
  lines no step placed no simple rule matches: the section's own kind
  agrees with the classifier on 12% of them, the summary on 37%; the
  headings over some of them are 2026-0081's, promoted to Next.
- **The 82% traced, on 2026-12-08:** step 11 of 2026-0079 scored the
  sieve with the classifier's label for its title-again lines too,
  which the sieve leaves out and the classifier never reads; 81%, at
  that commit as now, is what it does (2026-0079's record has it).
- **Step 7 done, on 2026-12-08: the classifier in the sieve, by
  default.** `chunk`, `chunkd`, `view`, `lines -sieve` and `pipeline
  run` place the lines by the sieve with the classifier, and stop,
  naming `-classify=false`, without ONNX Runtime or the model (the
  maintainer's choice, so that no run quietly differs); `-chunker`
  places them as before. `lines` and `chunk` place ads 2,000 at a time,
  the classifier asked of all their lines left at once, and it runs a
  pair it's given twice once, as 27% of them are repeats (66,445 lines,
  48,173 distinct). Over every ad, on the M2, alone:

  | | time |
  |---|---|
  | `chunk`, the chunker | 27.9 s |
  | `chunk`, the sieve with the classifier, in blocks | 7 m 25 s |
  | `chunk`, the same, repeats run once | 6 m 26 s |
  | `lines -sieve`, an ad at a time | 9 m 43 s |
  | `lines -sieve`, in blocks | 7 m 8 s |
  | `lines -sieve`, in blocks, repeats run once | 6 m 1 s |

  The maintainer is wary of the time; quantizing the model is idea
  2026-0083, and 2026-0081's rules would ask it of fewer lines.
  The embedded share goes from the chunker's 77.3% to 82.3%: the sieve
  alone embedded 75.2%, and the classifier places in the job's kinds
  most of the 55,348 lines it left out, a tenth of them boilerplate.
  Chunks: 196,293 against 178,846.
- **Outcome:** against Done when, the classifier places the flagged
  lines better than the rules and the word-count classifier: with the
  sieve, 81% of the 214 judged test lines in six kinds, against the
  rules' 59% and the word-count classifier's 62%; in eight kinds alone,
  bge-small 58%, 65% with D11, against 47% and 54%. It runs from Go,
  its kinds Python's but for the "Job" lines' rule. What it doesn't
  place, the employer's setting told by what it does, is idea 2026-0084.

