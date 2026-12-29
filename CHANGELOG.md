# Changes

What changed in each release of JDC Lab, newest first. Each release's
entry is also its signed tag's message. Versions follow
[semantic versioning](https://semver.org), loosely, as befits a lab:
before v1, a release that changes how the lab is set up or worked on
bumps the minor version.

Work collects under Unreleased on `develop`, and becomes a release's
entry when it's tagged ([docs/MAINTAINING.md](docs/MAINTAINING.md#releases)
has the steps).

## Unreleased

- Docs: the roadmap is now
  [docs/changes/ROADMAP.md](docs/changes/ROADMAP.md), beside the change records,
  and its items go by priority, in High, Medium and Low lanes, rather than in
  Next and Later.
- grammar v0.11.0, whose repeats follow Raku more closely, and which can print
  a grammar as EBNF. Nothing the lab finds changes: every pipeline stage's
  output is the same, and every fact and check in the samples. Reading facts
  takes the same time (448 ms and 447 ms, eight runs each, interleaved).
- grammar v0.10.2, whose searches go straight to the next place a match can
  start. The lab searches lines, most of them short, so it gains little:
  reading facts takes 1.2% less time (445 ms to 440 ms, eight runs each,
  interleaved). Every pipeline stage's output is the same, and every fact
  and check in the samples.
- grammar v0.10.1, on scalar v0.6.8. It mends how grammar treats data that
  actions return, and the lab has no actions, so nothing changes: every
  pipeline stage's output is the same, and every fact and check in the
  samples.
- grammar v0.10.0, with its native matches: plain Go values, with no scalar
  data built for them. The two code assertions, and reading facts and
  checks, use them. Reading facts takes 13% less time than with v0.9.0
  (516 ms to 449 ms, eight runs each, interleaved), with half the
  allocations: the assertions alone save 9%. Every pipeline stage's output
  is the same, and every fact and check in the samples.
- `MayHold`'s checks for a digit stay, measured again with native matches:
  without them, reading facts took 2.7% longer.
- grammar v0.9.0, whose `|` tries its branches in Raku's order, found by an
  automaton. Every pipeline stage's output is the same, and reading facts
  takes 8.7% less time than with v0.8.0 (561 ms to 512 ms, five runs each,
  interleaved).
- grammar v0.8.0, from v0.6.1. Lines now end where Raku's do, so `\n` and
  `$$` know `\r\n`, and a rule can take arguments and declare variables,
  which the lab's grammars don't use yet. Every pipeline stage's output is
  the same. Reading facts takes the same time, with 5% fewer allocations.
- `MayHold`'s checks for a digit stay, though grammar now rejects such a
  line cheaply itself: without them, reading facts took 2.8% longer, with
  9% more allocations.
- **The sieve has a repository of its own,** private, to be worked on
  and deployed there: the library, the service and their tools, with
  every artefact they were built from, the ads, the classifier's base
  model and the tools to rebuild each, so it needs nothing from the
  lab. Checked from fresh clones on an M2 Mac and an Intel laptop under
  Linux: both give every golden answer, and both retrain the
  classifier, though only Apple silicon's GPU, which trained it,
  reproduces it exactly; on any CPU, 13.8 percent of answers moved.
  The lab keeps its own copy (roadmap 2026-0117; [record](docs/changes/2026-0117-the-sieve-in-a-repository-of-its-own.md)).

## v0.16.2 (2026-12-16)

Python packages bumped for security advisories

- **Three Python packages bumped for security advisories:** filelock
  4.3.0, soupsieve 4.0 and tornado 6.6.1, fixing 32 advisories (one
  high, in soupsieve). None is imported by the lab's own code; they come
  in with torch, Hugging Face and Jupyter.

## v0.16.1 (2026-12-16)

Headings in plain text, and the platform in the version stamp

- **Headings in plain text** (record
  [2026-0121](docs/changes/2026-0121-headings-lost-in-plain-text.md)):
  an ad with no markup to mark its headings, as one pasted as text,
  has them found by how they stand: a short line set off by blank
  lines, with "&" in it, in title case, or with a known
  heading's words, or one in title case with its lines straight after
  it; but not in a list a colon introduced. A line that is exactly a
  known heading, "&" read as "and" ("Skills & Experience"), is one
  however it stands, as, in an ad with no markup, is a short line
  wholly of heading phrases ("Desirable Skills"). Lines in a row opening with
  "+", ">", a dash, or an item's number or letter ("1.", "a)", "(i)")
  are a list, and a numbered item shows its number alone. Pasted as
  text, the run's ads had 14.0 percent of their lines placed apart
  from where their HTML put them; now 9.7 percent, by rules alone, and
  6.4 percent with the classifier, from 10.5.
  Over the run's real ads, 484 more headings (95,639 to 96,123), 105
  fewer ads with none, and 105 more lists. The
  try page pastes an ad copied from a web page as its HTML, and keeps
  plain text's blank lines.
- **The platform in the version stamp:** every answer, and the key of
  each classifier verdict kept in the cache, names the operating system
  and architecture it was made on (`linux/arm64`), as the same
  quantised model can rank a line differently on another CPU. A cache
  shared between platforms no longer serves one's verdicts to another.
- **The wash-up before v0.16.1** found `pipeline run` clearing a run's
  whole folder, so a run of `latest` deleted the places `chunk -places`
  writes beside it, which `sieved -places` reads, and the retrieval
  set: `sieved -places` would then refuse to start (SIV602T). A run now
  clears only what it writes. SETUP.md's steps for timing `sieved`
  timed its cache, not its work, unless it was started with
  `-cache-size 0`, and now say so. Judging the 36 changed ads of the
  2026-12-01 sample blind, before and after, found two more, both
  fixed: a line ending in "!" was taken as a heading by its lines
  straight after it ("Join our team as a Room Leader!"), and a heading
  of requirements' and benefits' phrases took benefits from "training"
  ("Experience, Training and Qualifications"); it now takes its first
  phrase's kind, in 85 headings over 84 ads.

## v0.16.0 (2026-12-15)

`sieved`, the sieve as a service, in an image, with a cache and the figures for deploying it

- **`sieved`, the sieve as a service** (roadmap 2026-0114;
  [record](docs/changes/2026-0114-sieved-the-service.md)):
  `POST /v1/parse` takes a batch of ads and gives each ad's text,
  chunks or facts, with a status for each; `GET /health` and
  `GET /v1/ready` say whether it lives and takes work. It sheds load
  with 503 and `Retry-After` rather than queueing, stops each request
  at its deadline or when its caller goes, limits what a request may
  hold, and stops cleanly, finishing what it has. Every setting is a
  flag and an environment variable; its logs are JSON with `SIV` codes;
  it sends traces and metrics by OTLP over HTTP only when configured.
  `-try` serves a page to paste an ad into. The handler is a package of
  its own, `pkg/sieve/server`, for a deployer's own program. Given the
  run's places, its chunks are chunkd's over 500 random ads. chunkd's
  `POST /api/chunk` is gone, in its favour.
- **The library, readied for it:** the classifier stops between its
  batches once the deadline comes or the caller goes, rather than
  running to its end; an ad not reached because the caller went is
  `SIV499I`, apart from the deadline's `SIV504E`; an ad's token totals
  come in a `totals` object, there only with the chunks, so zero no
  longer reads as not asked for; a chunk's use is `leave_out` on the
  wire, not "leave out"; the classifier's threads are a setting,
  `$SIEVE_THREADS` or `onnx.Threads`; and the places the sieve knows
  are an option, `Options.Places` or `$SIEVE_PLACES`, in the version
  stamp, which `chunk -places` writes from a run. Before, the lab's
  process-wide places reached the library unseen, so its answers
  depended on something its version stamp didn't name. chunkd's pages
  and answers are unchanged over 500 ads.
- **Its wash-up:** a caller sending its body slowly held one of the
  service's few slots until the 30-second read timeout, rather than the
  2-second deadline, so a handful of slow callers would have shed every
  other request; the body is now read within the deadline, a slow one
  answered 408, `SIV408E`. A wrong path or method, a bad flag and a
  failure to free the classifier now carry codes too, as every other
  failure does.
- **`sieved` in an image, and a demo** (roadmap 2026-0115;
  [record](docs/changes/2026-0115-the-image-and-the-demo.md)): one
  image for amd64 and arm64, with ONNX Runtime built in, run as a user
  with no privileges, the classifier, learned headings and places
  mounted read-only; `docker compose up` runs the demo, with the page
  to try it. In the image, its chunks are chunkd's over 500 random ads.
  CI builds and starts the image on both architectures, and publishes
  nothing. `sieved -grace` keeps taking work for a while after a signal
  to stop, answering `/v1/ready` with 503, so a load balancer can stop
  sending first; off unless set.
- **A cache, and the figures for deploying** (roadmap 2026-0116;
  [record](docs/changes/2026-0116-the-cache-and-the-figures.md)): the
  library looks up each ad's result, and each line's verdict from the
  classifier, in a cache before working it out, `Options.Cache`, an
  interface of bytes by key, with one in memory, `MemoryCache`. Over
  every ad of the run, 27.6% of the lines the classifier is asked about
  repeat another. A store that fails never fails a request: it's
  logged, `SIV810W`, and the work done. `sieved` caches in 256 MiB by
  default, `-cache-size`, and limits Go's heap to the cache and 128 MiB
  more, unless `GOMEMLIMIT` is set: without the limit, its peak over a
  full run was 695 MiB, and with it 586 MiB, no slower. `VectorKey` is
  the key for the vectors to come. `sieve-figures` takes the figures a deployment is sized by,
  with the conditions they were taken in, so a rerun compares like for
  like: an ad takes about 6 ms with the classifier, of which HTTP and
  JSON are about 6%; batches of 50 give 115 ads a second against 85;
  the cache makes a whole run 13% faster.
- **Their wash-up:** with a cache, a classifier that ranked one line
  too many had its verdicts matched to the wrong lines, the ad answered
  as placed and both kept in the cache, so a faulty model's answers
  would have gone on being served after it was fixed, as long as the
  cache held them; one too few failed the ad, but kept verdicts for
  lines they weren't about. Without a cache, both fail the ad. Now an
  answer for the wrong number of lines fails it either way, and none
  of it is kept.
- **`test-all.sh` checks Go's formatting,** as CI does: a test file
  gofmt would have changed passed here and failed CI.

## v0.15.0 (2026-12-14)

The sieve as a library, `pkg/sieve`, for another Go module to import, with chunkd on it

- The sieve as a library, `pkg/sieve`, which another Go module can
  import: a batch of ads in, and for each its status and only the
  artefacts asked for (the text to embed, the chunks with what placed
  each, the facts) out, under one version stamp. An ad that panics
  fails alone; ads a deadline stops are marked to send again. Failures
  are `SIV` diagnostics, listed in docs/DIAGNOSTICS.md. The classifier
  is passed in, `pkg/sieve/onnx`'s checked against a manifest of
  checksums, `SHA256SUMS`, which the classifier's folder now needs
  (docs/SETUP.md). chunkd runs on it, its pages and answers unchanged over
  500 ads. A wash-up before `sieved` found the worst faults: the
  version stamp was the same under `go run` and in tests whatever the
  code, and blind to grammar's and scalar's versions and to the
  classifier's labels, which would have let a cache serve stale
  answers; a failing classifier was blamed on each ad, as the caller's
  error, after being asked again of every ad alone; and an artefact
  asked for twice came back twice. Each is fixed, with a test. An ad
  with no text, which came back `ok` and empty, now fails alone, as
  `SIV422E` (roadmap 2026-0113;
  [record](docs/changes/2026-0113-the-sieve-as-a-library.md)).
- grammar v0.6.1, taken up so that `GOWORK=off` builds, CI and a fresh
  clone run the grammar the lab already ran locally. v0.6.0's one
  breaking change, a rule ending its line or followed by `;` or `}`,
  touches none of the lab's grammars. Every pipeline stage's output is
  the same, and every ad's chunks with it: 81.3% embedded, 205,823
  chunks, 86,694 facts.

## v0.14.1 (2026-12-12)

grammar v0.5.6, whose phrase needs and anchored search the sieve's profile asked for: every ad 28% faster without the classifier, every output the same

- grammar v0.5.6, with two changes the sieve's profile asked for,
  measured here before grammar's release. Phrase needs: a search
  rejects a line holding none of the words every match needs (grammar
  2026-0026), as 98% of the sieve's 718,049 cue searches over 3,000 ads
  found nothing. And a search anchored at `^`, as `wording.Of`'s is, is
  tried only at the start (grammar 2026-0032). `chunk -json` over every
  ad went from 58.3 s to 41.8 s without the classifier (−28%), and from
  238 s to 231 s with it, the classifier most of that. A run one stage
  at a time went from 43.1 s to 39.2 s, heading-counts 20% faster.
  Every output is the same, byte for byte.
- `MayHold`'s check by hand for the pattern grammar is gone, as
  grammar's phrase needs beat it: on v0.5.6, reading facts is 6%
  quicker without it, and 9% quicker than on v0.5.5 with it (613 ms to
  558 ms). The schedule grammar's check stays, as grammar's needs can't
  be as sharp for it.
- The wash-up before v0.14.1 found the schedule grammar's check
  untested where it folds letters to ASCII, as `:i` folds the long s:
  its only tests went with the pattern check, and breaking it failed
  nothing. Now tested; and PIPELINE.md's figures for the sieve without
  the classifier given one basis.

## v0.14.0 (2026-12-12)

The chunker retired, the sieve placing every program's lines; the ad's own facts back in its details; the facts-as-filters test rerun on the sieve's facts

- The wash-up before v0.14.0 found, each fixed with a failing test
  first:
  - a fact written two ways ("Full Time", "full-time"; "£30,000 per
    annum", "Salary: £30,000 a year") listed twice in an ad's details,
    5,958 times over every ad, as the sieve listed facts once by their
    text where the chunker had by their values;
  - `headingrules` telling you to run `lines -sieve`, gone with the
    chunker, and every embedded chunk saying it was placed so;
  - a details chunk of facts alone, as the checks make, shown as
    "(nothing under it)" on the pages and as nothing in `chunk`'s text;
  - PIPELINE.md and the README still describing the chunker's guess at
    unmapped sections, and `repeated.tsv` as the boilerplate's verdict,
    as if current.
  Every chunk's text is unchanged; the facts test's set is the same.
- The sieve's details list again the facts the chunker read from the
  whole ad, which the sieve had never taken over, since it became the
  default on 2026-12-08: remote or hybrid weighed across the ad, so
  "remote location of the home", "not suitable for remote" and "3 days
  office / 2 days WFH" aren't remote (remote 952 to 190, hybrid 2,714
  to 3,211, and the facts test's listings back to the chunker's 180
  and 3,040); the checks a job requires, 9,921 in 6,766 ads, from none;
  on-target pay with no currency sign; and pay given way to the same
  figure with its basis, which the sieve had lost where an ad states
  its pay twice, plain first (798 ads). Every chunk's text is
  unchanged; facts 81,484 to 85,691 (roadmap 2026-0119;
  [record](docs/changes/2026-0119-the-ads-own-facts-back-in-the-sieve.md)).
- The test of facts as filters, run again on the sieve's facts:
  filtering still beats embedding the fact, 0.647 against 0.330
  precision at 10 for a place and 0.629 against 0.365 for a work
  pattern (0.589 on the chunker's facts), contract read right 24 times
  in 29, from 25 in 46. It found the sieve reading remote and hybrid
  line by line, without the chunker's weighing of the whole ad, since
  2026-12-08: remote was right 3 times in 17, as "remote location" and
  "not suitable for remote" counted (roadmap 2026-0118;
  [record](docs/changes/2026-0118-facts-as-filters-on-the-sieves-facts.md)).
- The chunker is retired: the sieve, the default since 2026-12-08,
  places every program's lines. `-chunker` is gone from `chunk`,
  `chunkd`, `view` and `pipeline run`, and chunkd's and `chunk -pages`'s
  pages show the sieve's chunks alone; `lines` writes the sieve's lines,
  so its `-sieve` goes; `shape` places its chunks by the sieve, as
  `chunk` does; and `retrieval-set` takes each ad's work patterns from
  the sieve's facts, with `-classify` and `-learned` as the others have
  (the work patterns of 5,880 of 27,094 listings changed, 21.7%, as the
  sieve's facts rules are the newer: `contract` 4,047 to 1,713,
  `permanent` 7,178 to 5,970). So `shape` and `retrieval-set`, like
  `chunk`, need ONNX Runtime and the model unless `-classify=false`.
  The boilerplate stage stays, as the view's picking and the retrieval
  test read it. The run's figures are unchanged, every
  ad's chunks byte for byte (29,240 ads), and the retrieval test's set is the same.
- The classifier's training chain, which started from the chunker's
  lines, goes with it: `trainset`, `testset`, `labelcheck`, `testscore`
  and `sievecheck`. The training set, labels and judgements they made
  are kept, and the classifier is unchanged; their figures stand as
  history in PIPELINE.md (roadmap 2026-0111;
  [record](docs/changes/2026-0111-the-chunker-retired.md)).

## v0.13.1 (2026-12-11)

The error rate measured again at v0.13.0, no measurable change at 13.5%; facts still misread fixed, and the night's fixes washed up

- Measured again at v0.13.0, on a fresh draw: 13.5% of lines on the
  wrong side of what's embedded (7.4% to 19.5%), against v0.12.0's
  10.9%, no measurable change; facts 6% wrong by the maintainer, about
  16% by their lines, checked. On lines, the maintainer kept his own
  verdict on 24 of the 41 the Claude judge differed on, so its verdicts
  are a prompt for a second look, not a measure.
- Facts still misread at v0.13.0, read rightly: a period after a space
  or a word ("/ hour", "gross per week"), a range whose figures each have
  their period ("£16.50p/hr-£17.50 p/hr"), and a pattern's word that
  isn't the job's, qualifying a career or training ("hybrid training"),
  in an agency's name, or of permanence only perhaps on offer. Facts
  82,643 to 82,491, most of the change ranges made one (roadmap
  2026-0110).
- An agency's line saying it's working with an employer "to recruit a…"
  role says who's sought, the summary, not the pitch: 5 lines.
- The mini wash-up before v0.13.1 found the night's own fixes
  overreaching: "a full-time training role" and "a part-time Course
  Leader" lost their pattern as if training or a course were qualified,
  "a permanent role; overtime may be available" lost permanence, "to
  recruit a diverse workforce" counted as who's sought, and a dashed
  range merged across currencies or high to low, losing its currency.
  Each is fixed with a test; 37 lines moved over v0.13.0, embedded
  81.3%.
- `cmd/errorrate`'s page of lines shows each among the three lines
  before and after it in its ad, as a line alone can be too little to
  judge by (roadmap 2026-0097's draw, again, at v0.13.0).

## v0.13.0 (2026-12-11)

How often the chunks are wrong, measured for the first time, and what it turned up fixed: embedded 80.7% to 81.3%, the classifier's second opinion tried and dropped, and a wash-up of the day's own rules

- The wash-up before v0.13.0 found, in the day's own rules, a job's
  pattern dropped when its word also named an agency's kind in the same
  line ("Unlike a permanent agency, this post is permanent"), a benefit
  naming a check ("Free annual medical check") made a requirement, a
  salary followed by a label ("£28,000 Additional benefits:") taken for
  a sum on top, "projects" anywhere making a salary a sum, figures of an
  hour and a year merged into one range, and an offer worded as a duty
  at a benefits list's end sent to the role; and `errorrate -n -1`
  panicked. Each is fixed with a test. Telling an offer from a duty
  under a benefits heading took three passes, by the word after the
  first ("Support from…", "Support with…" offers; "Lead…", "Supporting
  with…" duties), and is the rule to watch in the next judged draw.
  384 lines moved; embedded 81.3%. The round of chunks the maintainer
  reads before a release was skipped this time, at the maintainer's
  word: the day's judged samples, 2026-0097's 400 items and 240 lines
  each rule moved, stand in for it.
- What 2026-0097's samples turned up, fixed: embedded 81.3% (80.7%), in
  205,386 chunks; facts 82,643; ads with no summary 1,553, after the
  wash-up's fixes.
  - Who'd suit the job under an applying heading is the requirements
    (D13), when it names experience, a qualification or the title, and
    a line worded as what's required there takes its kind:
    1,612 lines no longer left out (roadmap 2026-0105;
    [record](docs/changes/2026-0105-whod-suit-under-an-applying-heading.md)).
  - What the employer is, does, serves and where it is, under its own
    heading, is the summary, its pitch still left out: 647 lines
    (roadmap 2026-0106; [record](docs/changes/2026-0106-the-employers-setting-under-its-about-heading.md)).
  - A check the candidate must pass, of a criminal record, drugs,
    health, background or credit, is a requirement, as safeguarding is:
    255 lines (roadmap 2026-0107; [record](docs/changes/2026-0107-checks-the-candidate-must-pass.md)).
  - Facts read rightly: pay's period after "basic salary" or in a rate's
    label, "between" ranges, a doubled pound sign, hours of "work a
    week", sums on top not the job's pay, and patterns naming an agency
    or permanence after a fixed term not the job's (roadmap 2026-0108;
    [record](docs/changes/2026-0108-facts-the-grammars-misread.md)).
  - Under a benefits heading, a call to apply and the employer's pitch
    are left out, and what's required or a duty takes its kind:
    632 lines (roadmap 2026-0109;
    [record](docs/changes/2026-0109-other-kinds-under-a-benefits-heading.md)).
- How often the chunks are wrong, measured for the first time, judged
  blind on random samples of every ad: 10.9% of lines are on the wrong
  side of what's embedded (5.5% to 16.4% at 95%), 10% of the embedded
  lines shouldn't be and 19% of those left out are the job's; 5% of the
  facts are misread or not the job's (2.2% to 11.2%), likely a floor
  (roadmap 2026-0097; [record](docs/changes/2026-0097-how-often-the-chunks-are-wrong.md)).
- `cmd/errorrate` draws the blind random samples to measure how often
  the chunks are wrong: 100 lines the sieve embeds and 100 it leaves
  out, mixed on one judging page, and 100 of the facts the details
  list, each with the line it was read from, on another. The judging
  page (`internal/judgepage`) now takes choices other than the kinds, so
  a fact can be judged right, not the job's, or misread (roadmap
  2026-0097; [record](docs/changes/2026-0097-how-often-the-chunks-are-wrong.md)).
- `cmd/errorrate -second` asks the classifier's second opinion of the
  lines a known heading placed in an embedded chunk, which it never sees
  when the sieve places lines: of 487,164, it finds 4,130 boilerplate
  with a probability of 0.6 or more, but judged, it's right on only 26
  of 100, so it doesn't overrule a heading. `cmd/lines -sieve` now says which
  lines are a list's item, and a judging page can show a line among the
  lines around it in its ad. `cmd/errorrate -review` writes a page of
  the lines two judges differ on, each with both verdicts, to judge
  again, as neither is taken as right (roadmap 2026-0097;
  [record](docs/changes/2026-0097-how-often-the-chunks-are-wrong.md)).

## v0.12.0 (2026-12-10)

The backlog closed: pay that isn't the job's out of the facts, a heading that only names its kind left out, the summary and the role sorted between them, the advertiser's own lines, repeats and an employer's inclusion statement out of the embedded text, and a line ending in a colon kept with its list in every move; a wash-up's fixes, and Go 1.26.12 for two net/http advisories

- The wash-up before v0.12.0 found six places where a move between
  chunks could break the rule that a line ending in a colon keeps its
  list: a framing line, a "Rewards:" label, an advertiser's heading or a
  motto could leave its list behind, and a repeated item could be taken
  from under the line introducing it, leaving that line alone. A line
  and its list now move together, or neither moves; and the lines
  tidied away ("What you'll need to succeed", "Personal Attributes") go
  to the boilerplate rather than vanishing, so a run's text still adds
  up. Seven rules that no test caught when switched off now have tests
  through the whole chunk step. Chunking every ad is about 9% quicker
  than at the wash-up's start, its output unchanged. 205,055 chunks;
  ads with no summary 1,595.
- A line introducing a list in the summary takes its list to the chunk
  it names: the duties to the role (669 lines), an offer to the benefits
  (434), what's required to the requirements (235) (roadmap 2026-0099;
  [record](docs/changes/2026-0099-lines-stranded-in-the-summary.md)). An
  empty summary takes the role's first line of prose, and a line framing
  the job in a later sentence counts: ads with no summary 2,304 to 1,571
  (roadmap 2026-0100; [record](docs/changes/2026-0100-the-summary-found-in-the-role.md)). From the maintainer's spot checks: a short line
  of pay is the benefits whatever its heading; a line only naming the
  role, and a bare label over the requirements, are left out; "What
  you'll need to succeed:" is "Essential"; a lone pay line a listed item
  repeats is left out; a lettered list under a list item is a list of its
  own; and one blank line sets two lists apart, on the page too.
  Embedded 80.8% to 80.7%, in 205,032 chunks.
- Roles and requirements that open with a bare list get "Responsibilities"
  and "Essential" over it, what follows staying after it as a closer
  (1,170 roles, 5,074 requirements); a sentence the ad says twice is
  embedded once (roadmap 2026-0096;
  [record](docs/changes/2026-0096-a-sentence-the-ad-says-twice.md));
  headings and lines naming only the advertiser, an employer's mottos,
  awards and "rewarding place to be" closers are boilerplate (roadmap
  2026-0103; [record](docs/changes/2026-0103-an-agencys-own-lines.md));
  training the employer offers, what's required and a benefits list
  leave the role and the summary for their own chunks (roadmap
  2026-0104; [record](docs/changes/2026-0104-training-the-employer-offers.md);
  and the first part of 2026-0099). A line opening by framing the job
  ("We're looking for…") is no longer a recruiter's notice for the
  recruiting it names (71 lines), and a role with a list of three tasks
  gives its framing lines to a missing summary (roadmap 2026-0100, D2 revised; [record](docs/changes/2026-0100-the-summary-found-in-the-role.md)).
  From the maintainer's before and afters of the 2026-12-01 sample's run. Embedded
  81.1% to 80.8%, in 203,702 chunks; ads with no summary 2,855 to 2,304.
- An agency's range naming supply or a term beside permanent work
  ("daily supply, long term and permanent opportunities", "Long-term and
  permanent opportunities") is the agency's, not the job's terms, as a
  range of two kinds of contract already was: 562 lines to the
  boilerplate, and permanent work patterns in the facts 7,965 to 7,463.
  "References" no longer reads as a referral reward, which had cost
  three lines their pay. The cues were already asked of every fact by
  the sieve; a details section's fields are the job's own terms, so
  they're left alone. Embedded 81.2% to 81.1% (roadmap 2026-0101;
  [record](docs/changes/2026-0101-the-agency-and-referral-cues-asked-of-every-fact.md)).
- An employer's inclusion statement in other words than "equal
  opportunities" ("We embrace diversity and believe that a balanced,
  inclusive workforce is crucial…") is boilerplate, where the classifier
  called it the summary; a welcome naming experience ("We welcome
  applications from teachers with experience across English…") is
  desirable, and one naming groups stays boilerplate. A candidate's own
  commitment, a perk of an inclusive culture and a school's inclusive
  education stay where they were. 97 lines to the boilerplate and 5 to
  the requirements; embedded 81.3% to 81.2% (roadmap 2026-0085;
  [record](docs/changes/2026-0085-an-employers-inclusion-statement.md)).
- A line whose only sums are a one-off or a bonus, a golden hello, a
  joining or sign-on bonus, a relocation package, is the benefits,
  whatever its heading: "A £500 Golden Hello is just one of the ways
  we'll reward you…" opened a role, so stopped the framing line after
  it making the ad's summary (the maintainer, on an ad of the
  2026-12-01 sample). 27 lines to the benefits, and 4
  more ads given a summary (roadmap 2026-0090, 2026-0100; [record](docs/changes/2026-0090-pay-that-isnt-the-jobs-pay.md);
  [record](docs/changes/2026-0100-the-summary-found-in-the-role.md)).
- The summary and the role are sorted between them once every line is
  placed: where the role is a list alone, the summary's last paragraphs
  about the task go to its head (542 paragraphs in 511 ads; roadmap
  2026-0098; [record](docs/changes/2026-0098-the-roles-prose-found-in-the-summary.md));
  where an ad has no summary, the role's opening lines that frame the
  job, at most two, make one (880 lines in 688 ads, ads with no summary
  3,522 to 2,852; roadmap 2026-0100; [record](docs/changes/2026-0100-the-summary-found-in-the-role.md)).
  A summary line labelled "Benefits:" goes to the benefits, and a role
  line ending with a colon heads its list in place of
  "Responsibilities". The walk back from the summary's end steps past
  a closing paragraph, the job's terms, who'd suit or a pitch, and a
  line introducing the role's list moves with the task's paragraphs
  (160 more in 145 ads, the maintainer's 10 before and afters all
  right). Judged blind, 88 of 100 moved lines right, none
  of the summary's wrong; the maintainer's reading of 12 ads, 10 right
  and the other 2 now fixed. Embedded 81.3%, in 202,846 chunks.
- A heading that only names its chunk's kind, however it's worded
  ("Duties will include:", "Skills & Experience", "In return for the
  above you can expect to receive:"), is left out of the chunk: 7,688
  heading lines; the normalised view heads each part with its kind. One
  that names the work ("Your Day-to-Day") is "Responsibilities" over
  what it heads, prose or list. "Responsibilities", "Essential" and
  "Desirable" stand apart in a chunk, a blank line before and after,
  and are subheadings in the normalised view; requirements that are a
  list alone are under "Essential", as a role that is only a list is
  under "Responsibilities": 5,626 more. Embedded 81.3%, in 202,166
  chunks (roadmap 2026-0091, idea 2026-0095;
  [record](docs/changes/2026-0091-a-heading-that-only-names-its-kind.md)).
- A sum that isn't the job's pay is no fact of the details: a golden
  hello, a joining or sign-on bonus, a relocation sum, a bonus or
  allowance on top, an overtime rate, a project's value or a turnover
  ("project values around £5m" was pay of £5). 2,195 pay facts out,
  facts from 86,892 to 84,697; the lines stay embedded (roadmap
  2026-0090; [record](docs/changes/2026-0090-pay-that-isnt-the-jobs-pay.md)).
- Pay's basis, ranges and hours read as they're meant: "£42-48,000" is
  from £42,000, not £42; "uncapped OTE" and "estimated earnings" are on
  target; an extra that can be earned ("a further £8,000") is a sum;
  "Hours: 40 per week" is hours, not pay of 40 a week; "2 hours away" is
  no hours; and a postcode's "0PA" or "6PH" isn't pay, so 127 lines of
  hours or a place leave the benefits for the details. Facts 84,697 to
  84,026 (roadmap 2026-0090; [record](docs/changes/2026-0090-pay-that-isnt-the-jobs-pay.md)).
- A role that is only a list, its responsibilities alone, is under the
  subheading "Responsibilities" too, as the role's list after its prose
  is: 6,955 ads (the maintainer, on an ad of the 2026-12-01 sample;
  roadmap 2026-0080; [record](docs/changes/2026-0080-role-and-requirements-subheaded.md)).

## v0.11.0 (2026-12-10)

All pay embedded in the benefits, straplines split into their pieces, the role and requirements subheaded, and a classifier half as deep, MiniLM-L6, 1.76 times faster; a wash-up's and a round of reading's fixes

- What the maintainer found reading a round of the chunks of the 2026-12-01 sample is
  boilerplate, wherever it is: an employer's closing invitation ("…,
  this is a rewarding place to be", 244 lines), a bank role's clause of
  what cover is (142), a code of four figures or more as a paragraph
  ("0854", 127, but not "2391" in a list, a qualification), and "Terms &
  Conditions Apply" alone; "Package Description" is a heading of the
  benefits, left out. 541 lines leave the embedded text, now 81.4% of
  an ad's tokens (found in the wash-up).
- The details list each fact once, however often its ad says it:
  11,352 repeats in 6,886 ads gone, 86,892 facts.
- "An asset", "a plus" and "an advantage" mark a requirement as
  desirable only as a verdict on it ("is a big plus", "would be an
  advantage, but none is essential"), not wherever the words come up
  ("maintain an asset register"), nor in a line that says it's
  required: 5 ads' "Desirable" subheading moves, 4 of them gained
  (found in the wash-up).
- A place at the head of a strapline whose words are also the title's
  ("📍 Leeds | 💰 £25,000" under "Warehouse Operative Leeds") is the
  job's place, not the title in short, left out: 11 ads lost their
  place as a fact (found in the wash-up).
- The classifier is MiniLM-L6, half bge-small's depth: a run of every
  ad takes 215 s rather than 378 s. It places 76% of the hardest test
  lines against 80%, but where the two differ on whether a line is
  embedded, a blind sample judged them about as often right, 51 and 49
  of 100. 81.5% of the text is embedded, as before (roadmap 2026-0086; [record](docs/changes/2026-0086-a-smaller-classifier.md)).
- A job board's code on a line of its own ("INDPSAL", "#LI-KC1", a line
  opening with one) is the recruiter's, boilerplate, not a heading, in
  1,831 ads; a bold line of terms between bars is a strapline, split,
  not a heading; and "UK work authorisation required", in bold, is the
  right to work, a requirement (roadmap 2026-0042; [record](docs/changes/2026-0042-codes-and-straplines-arent-headings.md)).
- "Essential" heads the essential requirements wherever the desirable
  follow them, and any essential heading without a closing colon, as
  the maintainer refined 2026-0080 ("Essential Experience & Skills")
  (roadmap 2026-0080; [record](docs/changes/2026-0080-role-and-requirements-subheaded.md)).
- The sieve's role and requirements chunks keep their pairs apart by
  their shape: "Responsibilities" over the responsibilities after the
  role's prose, in 8,038 role chunks; "Desirable" over the desirable
  after the essential, in 5,364 requirements chunks; "Essential" over
  the essential where the requirements open with prose, in 641; each in
  place of the ad's own heading. The right to work and safeguarding
  close the requirements as a paragraph of prose. The normalised
  description shows the subheadings (roadmap 2026-0080; [record](docs/changes/2026-0080-role-and-requirements-subheaded.md)).
- A line of pieces between bars with label emoji among them ("📍
  Scunthorpe | 💰 Up to £24 per hour + Bonus | 🕐 Monday to Friday") is
  a strapline wherever it is, its emoji gone and no label written, its
  pieces placed by the facts and the pay; every clock face is Hours; and
  📞 is no label, as it's as often decoration ("📞 Participate in an
  on-call rota"). Straplines are split in 754 ads, against 618 (roadmap
  2026-0027; [record](docs/changes/2026-0027-what-label-emoji-mean.md)).
- " / " splits a strapline too where it comes twice or more
  ("Manufacturing Engineer / Darwen / £40,000 to £50,000 Per Annum /
  Permanent"), as the maintainer extended 2026-0089's D1; 18 ads
  (roadmap 2026-0089; [record](docs/changes/2026-0089-straplines-split-into-their-pieces.md)).
- A warning of recruitment fraud ("If you receive suspicious outreach
  claiming to be from us…") is the recruiter's notice, boilerplate, not
  the benefit or requirement its heading made it: 74 embedded before,
  none now.
- A strapline atop an ad, its title, places, terms, pay and perks on
  one line ("Sales Engineer Birmingham £45,000 - £50,000 + Commission +
  Training + Progression"), is split at " | ", " + " and " - " into its
  pieces, each placed: the title left out, pay and perks the benefits,
  places and terms the details, the rest the summary. 2,305 pieces in
  618 ads, which had been embedded whole in the summary; 90% of a sample
  judged right (roadmap 2026-0089; [record](docs/changes/2026-0089-straplines-split-into-their-pieces.md)).
- A known heading places its list, not the prose that runs on after it
  with no heading between, as often the recruiter's sign-off ("Please
  visit our website to view other positions…") as the job's: 3,805 such
  lines leave the embedded chunks for the boilerplate, and 82.5% of an
  ad's tokens embedded becomes 81.6%. "… will need" heads the
  requirements too ("The Successful Sales Engineer Will Need:"), where
  its lines were left to the classifier and it uncategorised.
- An ad's keywords are a `keywords` field of the details, metadata, not
  embedded: a closing string of six or more items between bars, bold or
  not, and a list under a heading "Keywords". Over every ad, 107 more
  such fields; about 830 lines leave the embedded chunks, among them
  keyword items that had been taken for perks, requirements or the
  role (roadmap 2026-0029; [record](docs/changes/2026-0029-keywords-and-titles-read-as-fields.md)).
- "Rewards package" and "benefits package" are headings of the
  benefits, said whole, so the sieve leaves them out of the chunk, as
  it does "Benefits", where they were a line of it: 415 headings over
  every ad, most of one employer's ads. 85 lines under them, all
  perks, move to the benefits from the role and requirements.
- The sieve lists the facts of an ad's fields again, as the chunker
  does: "Salary: £55,000 - £65,000" written as a field was no pay fact
  since the sieve became the default in v0.10.0. Over every ad, 25,936
  facts come back, 97,841 against 71,905, and 18,940 ads have pay,
  against 13,599; no chunk's text changes.
- Every line of pay is the benefits in the sieve, embedded, a bare
  figure too ("£50k - £65k base salary"), and so is a field of pay
  ("Salary: £28,000"), where each was a fact in the details alone, out
  of search: 8,738 more lines and 8,656 fields, and 82.5% of an ad's
  tokens embedded, against 81.6%. Its pay is still a fact in the
  details, and the normalised description's benefits still open with
  it, each line once (roadmap 2026-0088; [record](docs/changes/2026-0088-all-pay-in-the-benefits.md)).

## v0.10.0 (2026-12-09)

A sieve places each line of an ad by default, its rules first and a small classifier, run from Go, for what they leave; pay in the benefits, lists between bars split, and a round of reading the chunks before each release

- A round of reading the chunks by hand comes before every release:
  how is in MAINTAINING.md's releases and PIPELINE.md, the findings
  kept in the data store as labelled examples. The second round, the
  maintainer's reading of four ads, found twelve things, eleven fixed
  in this release (roadmap 2026-0071; [record](docs/changes/2026-0071-a-review-loop-for-the-chunks.md)).
- The classifier's training set is in the private data store, so the
  model the sieve uses can be trained again; SETUP.md gives the
  command.
- The wash-up's fixes, before the release:
  - A heading goes in the chunk of its lines, whatever placed them, a
    learned heading, the company's pitch, the classifier, where the
    sieve left it uncategorised unless its own heading rule placed a
    line: 89,199 tokens of headings counted as what's left to place,
    the uncategorised 39% smaller, the embedded share 81.4% to 81.6%.
  - Pay described as a perk isn't read in the job's title opening the
    line: "Vehicle Technician £32,000 per annum" was the benefits, for
    "vehicle".
  - A line opening with a label ("Benefits: Company Van | Fuel Card |
    Paid Overtime") isn't split at its bars, which made its label an
    item and left the section unstarted; nor bars with no space either
    side ("A|B|C").
  - "48-hours notice" isn't hours, nor "a 3 day week in office" the
    working week.
  - The sieve returns an error, not a panic, where the classifier ranks
    too few lines or kinds; the classifier checks its labels and never
    loops on a batch size below one; `testscore` no longer scores a
    test line it can't find with another line's kind, and `testset`
    doesn't panic where `-per` is below `-disagree`.
  - `chunkd -chunker`'s pages place the sieve's tab as its flags say,
    not with the sieve's zero options; the four programs set the sieve
    up through one package, `internal/placing`; and `chunk`'s usage
    names its real flags.
- The learned headings are kept in the private data store, read at run
  time, not in the code: some named an advertiser or a person, as the
  ads used them. Without the store, the sieve places without them and
  says so. `headingrules -keep` adds to the headings kept before, where
  re-running the documented steps would have replaced all 177 with the
  next review's; and proposing refuses a run already placed by them
  (roadmap 2026-0081).
- Hours read as "40 hour week" and "a 37.5-hour working week", and a
  schedule as "a four-day week" or "4.5 day week" (`days_a_week`), so
  that "Monday - Friday, 40 hour week" in bold is a line of facts, not
  a heading over the paragraphs after it; a "3-hour training course"
  isn't hours. 366 lines move in the sieve, most to the details from the
  benefits, where hours closed a list.
- A list run along a line between bars or bullets ("Company Van | Fuel
  Card | Paid Overtime") is a list, each item placed on its own, where
  it has three or more items of at most six words, after the ad's
  header and not in bold: 2,502 more lines in 428 ads. Perks and terms
  leave the summary for the benefits and the details; a string of
  keywords is placed item by item, as before it was whole, which
  2026-0029 is to read as fields. The test lines hold at 80%, and
  `testscore` finds a test line by its ad and text where an ad's lines
  are numbered otherwise (roadmap 2026-0025; [record](docs/changes/2026-0025-split-inline-lists-into-items.md)).
- A job's reference ("JOB REF - 5464", "Vacancy Reference: 62471 AB",
  "…quoting job reference 54183") is the recruiter's, boilerplate, in
  the sieve, wherever it is: 315 lines, 180 of them closing a benefits
  list. A line of terms carrying one keeps its facts.
- A recruiter saying what it is ("… is a specialist recruiter for
  Engineering, IT, and Science roles") is its
  notice, boilerplate, in the sieve, wherever it is, unless the line
  says who's sought too, as an agency hiring for itself does: 534 lines,
  all 40 judged rightly moved. Embedded share 81.5% to 81.4%.
- "You'll also need:" and "You will also need:" head the requirements,
  where "you'll" alone made them the responsibilities: 557 lines, such
  as "Strong attention to detail" and "CSCS Black Card", leave the role
  for the requirements in the sieve, and the chunker's the same.
- Pay described as a perk, commission, a car, an allowance, a bonus,
  overtime, is the benefits in the sieve, embedded, where a line only of
  the job's terms went to the details alone, out of search: 3,154
  lines, all 60 judged rightly moved. Their pay is still a fact in the
  details, and a bare figure stays there alone. The normalised job
  description opens its benefits with the pay, for the chunker and the
  sieve alike (roadmap 2026-0087; [record](docs/changes/2026-0087-pay-in-the-benefits.md)).
- The sieve places the lines under 177 headings it learned from the
  classifier's labels, reviewed by the maintainer, itself, before the
  classifier is asked: 6,141 lines, 1,664 of them in another kind than
  the classifier gave ("Our Values" is boilerplate, not the summary).
  `cmd/headingrules` proposes them and writes those kept;
  `-learned=false` turns them off. It doesn't make a run much quicker,
  4%, as the classifier already runs a repeated line once (roadmap
  2026-0081; [record](docs/changes/2026-0081-rules-learned-from-a-models-labels.md)).
- The normalised job description on the pages names the role over its
  text when a summary comes before it, so the two read apart; with no
  summary, the role takes its place, unnamed (the maintainer's choice).
- A bold lead's colon after the bold goes with its heading, so a line no
  longer opens with ": " ("**NOTE**: Only candidates…"): 283 lines. A
  heading that only names its chunk's kind, "Job Responsibilities:"
  over the role, isn't repeated in the sieve's chunk, as the chunker
  has it: about a point of the text. "Your day will include" is a
  heading of the responsibilities (the maintainer's findings in
  two ads of the samples).
- The sieve, with the small classifier run from Go, places an ad's
  lines in `chunk`, `chunkd`, `view` and `pipeline run`, in place of
  the chunker's rules: 81% of the hardest judged lines in six kinds
  rightly, against 59%, and 63 of the maintainer's 91 lines where the
  two differ, against 20. It needs ONNX Runtime and the exported model
  (docs/SETUP.md), and stops without them; `-classify=false` runs the
  sieve alone, and `-chunker` places the lines as before. It's slower,
  5 m over every ad against 28 s, and embeds 81% of an ad's
  text, against 77% (roadmap 2026-0079 and 2026-0040;
  [record](docs/changes/2026-0079-a-sieve-beside-the-chunker.md),
  [record](docs/changes/2026-0040-sections-the-rules-cant-place-classified.md)).
- The sieve places the right to work needed, or visa sponsorship not
  offered, as a requirement, whatever the heading over it, and its
  "permanent" or "full" is no longer the job's work pattern: 1,314
  lines move, 404 out of the boilerplate, 293 out of the benefits;
  visa sponsorship offered is a benefit. Statements of safeguarding and
  the right to work come last in their chunk (roadmap 2026-0079, D17;
  [record](docs/changes/2026-0079-a-sieve-beside-the-chunker.md)).
- The six-kind classifier runs from Go, with no Python:
  `python/bin/export_classifier.py` exports it to ONNX,
  `internal/wordpiece` tokenizes as bge-small does, matching Python's
  tokenizer token for token on all 55,978 pairs of a run, and
  `internal/classifier` runs it with ONNX Runtime, Python's kinds on
  every test line. The lines the sieve leaves take 5 m 50 s, sorted by
  length into small batches, from 15 m 30 s (roadmap 2026-0036;
  [record](docs/changes/2026-0036-the-models-tokenizer-in-go.md)).
- What each kind of line is, for every way the lab labels lines, in
  [docs/KINDS.md](docs/KINDS.md); every line of a run's ads with the
  kind the rules gave it, and a flag where they're unsure, from
  `cmd/lines`: 101,223 of 758,299 lines flagged; a word-count
  classifier, the cheapest baseline, which agrees with the rules on
  83.3% of the lines they're sure of; and `cmd/testset`, which draws a
  test set of 300 flagged lines and lays it out to judge by hand
  (roadmap 2026-0040;
  [record](docs/changes/2026-0040-sections-the-rules-cant-place-classified.md)).
  And `python/bin/label_lines.py`, which asks a local language model,
  kept in `models/`, for a line's kind by KINDS.md's definitions; and
  `cmd/labelcheck`, which draws 40 of each kind a model gave and lays
  them out to check by hand; `cmd/trainset`, which gathers the lines a
  classifier learns from, and `python/bin/train_classifier.py`, which
  fine-tunes one and places the test lines. bge-small, fine-tuned on
  19,305 of Qwen3.5 4B's labels and 40,000 of the rules' lines, places
  65% of the judged test lines rightly, against the rules' 54% and
  DistilBERT's 62%.
- Short lines atop the ad that name places or state the job's terms,
  "Derby or Glasgow", "Harrow - Full-Time - October Start", are the
  details, no longer the summary's first lines: 909 lines in 823 ads.
  Found by the first 214 lines of roadmap 2026-0040's test set, judged
  by hand, on which the rules place 72% of the header's lines rightly,
  from 50%.
- Found in the first round of reading the chunks by hand, on two more
  ads (roadmap 2026-0071):
  - The employer's account of itself is boilerplate, the maintainer's
    choice: a company section's lines, but for its setting, which is
    about the job, and prose under a "Why …" heading of the benefits
    that speaks as the employer, "At Acme, we are committed to …".
    15,059 and 3,525 lines, in 5,419 ads, leave the embeddings; a
    perk said so stays, and pay in such prose is listed still.
  - A place's name alone atop the ad, "Warrington" in bold under the
    title, is the job's location in the details, not the summary's
    first line: 473 ads.
  - A line the ad repeats, or its title written again further down, is
    embedded once: 4,018 lines in 2,108 ads.

  - A sentence that says what the job is, "… is looking for passionate
    Primary Teachers & NQTs to work in schools across Carmarthenshire",
    stays embedded, with the summary, though an agency repeats it or
    it's in the company's text: 1,112 and 2,885 lines come back from
    the boilerplate, the company's its list items among them, which
    the employer's account of itself had taken.
  - A list of short items opening the ad, "Immediate start", "Central
    London", "Top London School", is its terms, in the details, a place
    as its location: 295 lines in 155 ads.
  - A referral scheme, "£100 Refer a Friend Scheme", is boilerplate
    wherever it is, and its reward no pay: about 1,800 lines, 831 pay
    facts.

  An ad's embedded text goes from 79.6% of its tokens to 77.3%, and
  nothing is now left out but as boilerplate.
- The benefits are embedded, as what a job offers is part of what a
  search finds, and of the normalised job description: an ad's
  embedded text goes from 67.2% of its tokens to 80.8%, in 16,920 ads,
  then 79.6% with the fixes below.
  Their lines of facts, 7,526, go to the details, as an embedded
  chunk's do, but they aren't asked whether they're boilerplate: asked,
  they'd lose 32,573 lines of a large employer's real perks, repeated
  across its ads. Of 40 lines judged, 26 are rightly embedded, short of
  the 34 asked for: terms of the job the details list already, applying
  and an agency's notices no opening finds, and headings of no known
  phrase (roadmap 2026-0072;
  [record](docs/changes/2026-0072-benefits-embedded.md)).
- Among the benefits, a field ("Hours: 8:30am - 5pm", "Ref: GC93845")
  leaves the text for the details, 1,868 of them; the section's heading,
  which only labels the perks ("The Rewards"), isn't embedded, 5,986;
  and an agency's notice or a call to apply within a line goes to the
  boilerplate, 3,095 lines. 520 facts of agencies' notices, wrongly
  listed as the job's, leave the details. The embedded share settles at
  79.6% (roadmap 2026-0072, after the check).
- A field whose label names the job's title, "Position: Permanent",
  leaves an embedded chunk with its facts listed still: 130 facts in 119
  ads were lost so, 100 of them work patterns.
- Found in the first round of reading the chunks by hand (roadmap
  2026-0071; [record](docs/changes/2026-0071-a-review-loop-for-the-chunks.md)),
  on an ad for a welder, and fixed wherever else they were:
  - A heading that only names its chunk's kind, "Requirements", "The
    Role", "Key Responsibilities", is no longer embedded as the chunk's
    first line: the chunk's kind says it. "Essential" and "Desirable"
    stay, over the requirements' sub-lists. About 45,000 lines, 155,000
    tokens, in 19,000 ads; and 1,427 embedded chunks that were a heading
    and nothing else are 230. A few names of sections are new phrases
    in `headings.txt` ("Key Responsibilities", "Key requirements"), so
    541 more plain lines start the section they name.
  - The title written again as the first line embedded, "Welder" over
    the summary, isn't embedded twice: 9,022 ads.
  - "Temporary" before a thing, "temporary fencing", "temporary works",
    "temporary fixes", is no work pattern: 797 ads read it so, among
    them permanent jobs.
  - Lines about applying and notices among the benefits, "What's next?
    Click APPLY now!", "Your data will be handled in line with GDPR",
    go with applying and the legal text, by their openings: 1,713 lines.
    The same openings take 379 such lines out of the summaries.

  An ad's embedded text goes from 68.4% of its tokens to 67.2%.
- Applying and legal text is boilerplate, whatever it says: its lines
  go to the boilerplate chunk, each marked "apply:" or "legal:", not to
  chunks of their own, and a field among them, such as a closing date,
  to the details. Nothing embedded changes; of the chunks' tokens, the
  boilerplate's share goes from 12.6% to 17.2%, and what's left out
  otherwise, now the benefits alone, from 18.4% to 13.9%.
- Every page that shows an ad, the chunker's pages and the chunking
  service's, can show it as written or, in a tab behind it, as the
  normalised job description its chunks make: its title, then its
  summary and role, as paragraphs with no heading, then its
  responsibilities, requirements and benefits, each under its kind's
  name, in that order, whatever order the ad wrote them in. The chunks' JSON gives it
  too, as `normalised`, for any page built from them (roadmap 2026-0073;
  [record](docs/changes/2026-0073-a-normalised-job-description.md)). A
  chunk's title on those pages is its kind alone, as what placed it, its
  heading among it, is said a line below.
- The sentences of a details section, left out of search as its
  metadata, are embedded: where their wording places them, or with the
  summary, unless they're found as boilerplate. 8,728 lines in 3,050
  ads, 191,574 tokens; an ad's embedded text goes from 67.2% to 68.4% of
  its tokens. Of 40 judged, 31 are right, three short of the 34 asked
  for, mostly requirements with the summary; of 20 left as details, all
  20 are rightly so (roadmap 2026-0070;
  [record](docs/changes/2026-0070-prose-under-a-details-heading.md)).
- A line whose bold opening runs on into its sentence, "**[Agency]**
  are working with …", in lower case or after a comma, is
  one line of text where it is, not a heading of no known kind over the
  rest, guessed at alone: 733 lines in 694 ads, 338 headings of no known
  kind fewer, and 398 more ads with every heading known. Of 40 judged,
  40 are right. 49 such lines join a details section and leave the
  embeddings, to be embedded again by roadmap 2026-0070, above
  (roadmap 2026-0067;
  [record](docs/changes/2026-0067-a-sentence-whose-opening-words-are-bold.md)).
- "NEED TO HAVE" starts the requirements, and "NEED TO DO" the
  responsibilities: they were headings of no known kind, in 21 and 18
  ads, so their lines were guessed at one by one. 7 headings are newly
  mapped, in 44 ads.
- Six kinds, for roadmap 2026-0079's sieve: the role takes in the
  responsibilities, and the requirements the desirable
  ([KINDS.md](docs/KINDS.md#six-kinds-for-the-sieve)); and
  `cmd/testscore`, which scores the kinds given to roadmap 2026-0040's
  test lines, by the rules, the word-count classifier or a model, in
  eight kinds or six, as the scratch scoring did. In six, the rules
  place 59% of the flagged lines rightly, bge-small 74% and Qwen3.5 4B
  79% (roadmap 2026-0079;
  [record](docs/changes/2026-0079-a-sieve-beside-the-chunker.md)).
  And `-sieve`, on `chunk`, `chunkd`, `view` and `pipeline run`, which
  places an ad's lines by the sieve (`internal/sieve`), not the
  chunker, sharing every stage before placement. Its first step takes
  out the lines stating a fact of the job, its pay, hours, schedule,
  postcode or work pattern, as details where they're only facts: 51,223
  lines, 7% of all; on 40 lines of each rule, judged, pay, schedules,
  hours and postcodes were all right, work patterns 34. Its second
  distils the lines atop the ad: places become the location, and the
  title again is left out, 1,965 lines; judged, places 38 of 40 and the
  title again 33. Its third finds the recruiter's lines, applying and
  notices, and the client's, its pitch, as boilerplate by what they
  say, before its fourth gives a line its heading's kind, in six kinds,
  or under a summary heading the kind its wording gives; a line saying
  who'd suit and then calling them to apply is a desirable requirement
  (KINDS.md's new hard case). Its fifth places the rest in order: the
  ad's opening the summary until a list begins, the company's and the
  notices' headings' lines, an unmapped heading's by its lines'
  openings, and a line closing a section that isn't of its kind placed
  again. On 600 lines judged where it and the chunker differ, the sieve
  was right on 388 and the chunker on 243; on the 214 test lines in six
  kinds, with bge-small, retrained in six kinds
  (`train_classifier.py --kinds 6`), on the 7% of lines it leaves, 81%,
  above Qwen3.5 4B's 79%, against the rules' 59%. Over every ad it takes 32 s, the chunker
  28 s. The cues it reads a line by are grammars in `internal/grammars`,
  their phrases and patterns in a data file, `cues.txt`. `cmd/sievecheck`
  draws lines where it and the chunker differ, to judge by hand on a
  page, blind to both. The pages of `chunk -pages` and `chunkd` show an
  ad's chunks as the sieve places them and as the chunker does, in
  tabs, the sieve's first. `cmd/lines -sieve` writes every line as the
  sieve places it, with its rule.
- Chunking every ad of the samples takes 28 s, where it took 16 s on
  2026-11-30: the rules added since, for facts and boilerplate, each
  cost 0.5 s to 2.6 s, timed at each commit on the same ads. Winning it
  back, roadmap 2026-0077, was dropped, as the sieve is the default now.

## v0.9.1 (2026-12-01)

The checks a job requires, remote and hybrid, and pay's basis read as facts; lists of bold-labelled lines kept together

- Wash-up: a details chunk said it was read by the five facts grammars
  alone, though the checks a job requires, remote and hybrid, and
  on-target pay with no £ sign are read apart, from all of an ad's text;
  its `placed_by` names them now, in 24,979 of 29,240 ads. And
  `facts.Find` no longer panics on a line that isn't valid UTF-8, found
  by fuzzing: no ad's text can be, as decoding makes it valid, but a
  caller of the package could pass one.
- A run of lines that each open with a bold label, "**Early:**
  06:00 - 14:00", "**Care** - We look after people", after a heading or a
  line ending in a colon, is read as the lines of a list under it, not
  each a heading of its own, with its line its only text, guessed at
  alone. 80 runs, 346 lines in 70 ads, 139 headings of no known kind
  fewer; of 37 judged, 35 are right (roadmap 2026-0028;
  [record](docs/changes/2026-0028-bold-labels-on-benefit-lines.md)).
- A pay fact says whether it's the base or what can be earned on target,
  `basis: base` or `basis: on target`, and `uncapped` where it is, by the
  words beside its figure; an on-target figure with no £ sign ("OTE 45k")
  is read too. A lone on-target figure, "OTE £60,000", is now the most,
  not the least, a job pays, in 711 facts, unless it's said to be a
  floor. 1,754 of 27,094 ads have a base, 1,095 an on-target figure. Of
  40 judged of each, 39 bases are right, and 35 on target, one short of
  the 36 asked for. No chunk's text changes (roadmap 2026-0066;
  [record](docs/changes/2026-0066-base-pay-told-from-on-target-earnings.md)).
- Remote is read as a job's work pattern only where nothing is required
  on site, by a list of wordings that are the job's: part of the week,
  travel, visits or a promise of flexibility is hybrid, saying "remote:
  with visits" where it's remote but for those, and a choice of the two
  is both. It was read in 869 of 27,094 ads, wrongly in 19 of the 21
  judged; now in 179, and of 40 judged, 33 are right, one short of the
  34 asked for. Hybrid, read in 3,028, is right in 39 of 40. No chunk's
  text changes (roadmap 2026-0047;
  [record](docs/changes/2026-0047-remote-read-only-where-its-from-home.md)).
- Docs: idea 2026-0065, characters cleaning misses.
- The checks an ad says its job requires are read into its details: DBS
  with its level, barred list, right to work, references, security
  clearance, minimum age, overseas police, drug test, and that
  sponsorship isn't offered, from all of its text, boilerplate too. 23%
  of ads have one, and in 45% of those it's nowhere in the embedded
  text. Of 40 ads judged, 38 have every check right. No other chunk
  changes (roadmap 2026-0062;
  [record](docs/changes/2026-0062-the-checks-a-job-requires.md)).
- A permanent job that's only offered, "the option to make this role
  permanent may become available", is no longer read from boilerplate
  as the job's work pattern. The details of 130 ads said "permanent" for
  it, 122 of them from one agency's sentence, which roadmap
  2026-0052's check, by distinct sentence, couldn't show the weight of.
- An ad's summary left with no text, all of it boilerplate, lines of
  facts or its title, is no longer a chunk: 995 of the latest run's
  29,240 ads had an empty one, marked to embed. In 152 more, such a
  section, joined to another, hid that one's heading.
- Docs: PIPELINE.md's Known gaps still had roadmap 2026-0052's row, with
  a link to nothing, though it shipped in v0.9.0.
- Docs: idea 2026-0064, headings with nothing under them.
- Docs: the rules hold, unchanged, on a fourth sample of 1,597 ads:
  81% of heading uses are of a known kind, as on the other three. Some
  of its ads' IDs are strings of letters, which needed no change.

## v0.9.0 (2026-12-01)

A service to try the chunker, and what boilerplate took from search given back

- Docs: roadmap items and change records are named by an id, the year
  and a serial, such as 2026-0033, rather than a bare number, as in the
  maintainer's other projects. Items 1 to 53 kept their numbers as
  serials, so "roadmap 33" in older commits is 2026-0033, and the
  records were renamed to their ids, the six for tasks taking 2026-0054
  to 2026-0059 in the order they were opened. Items that must wait for
  others say so with **Depends on:**, ideas give their date and size in
  lines of their own, and a record's open questions are numbered D1, D2
  and on.
- Docs: roadmap idea 2026-0040, a classifier for the sections the
  rules can't place, gains a way to build it, a small model fine-tuned
  on the rules' confident labels and a language model's, and a
  [record](docs/changes/2026-0040-sections-the-rules-cant-place-classified.md)
  of its open questions.
- Boilerplate keeps an employer's own account of the role: "we", "our"
  and "us" no longer make a text a footer, and a text phrased as a
  job's duty or requirement is no longer boilerplate for being found
  under other headings. 466 texts come back to search, 4% of the
  characters the verdict took out of it, which hid duties and
  requirements of the job ("As a Bank Care Assistant, you could be
  doing anything from …"). Boilerplate falls from 17.8% of the text to
  17.4% (roadmap 2026-0050;
  [record](docs/changes/2026-0050-an-employers-own-account-of-the-role.md)).
- `chunkd`, a service for the chunker on this machine: a page to find
  any ad of a run, by title, place, ID or the words of its text, such
  as an employer's name, or to paste a title and
  description, and see it beside its chunks; and a JSON API for the
  same, `GET /api/ads`, `GET /api/ads/{id}` and `POST /api/chunk`. It
  loads a run in about a second and chunks an ad in milliseconds;
  `watchexec`, a new optional tool, starts it again when the code or
  the run changes (roadmap 2026-0060;
  [record](docs/changes/2026-0060-a-chunking-service-and-a-page-to-try-it.md)).
- Docs: roadmap 2026-0051, judging mixed paragraphs sentence by
  sentence, is dropped: simulated over the run, it keeps 0.4% of their
  text out of boilerplate, and none of the job's terms in them, as an
  agency's sentences are repeated as often as its paragraphs. The
  checks a job requires, most of those terms, become roadmap 2026-0062,
  read as metadata ([record](docs/changes/2026-0051-boilerplate-judged-sentence-by-sentence.md)).
- Facts of the job stated in boilerplate reach the details: a
  schedule, pay that isn't a referral reward or turnover, and a work
  pattern that isn't an agency's notice or range, sentence by sentence
  ("This advert is for a temporary position" beside an agency's
  notice). 1,409 ads gain 2,226 facts, and 687 a kind they had none of;
  33 of 40 judged are the job's. Before, a sentence found as
  boilerplate gave the details none (roadmap 2026-0052;
  [record](docs/changes/2026-0052-facts-of-this-job-read-in-boilerplate.md)).
- Docs: idea 2026-0063, the same cues for every fact read.
- Boilerplate keeps an employer's account of its setting, found in its
  company sections, where it says what the place is ("a specialist
  independent school", "a luxurious care home"), whom it serves by age,
  or its size, and isn't an agency's. 85 texts come back to search, and
  36 of 40 judged are a setting or mixed; a first rule, any text naming
  a setting, kept as many pitches as settings and was narrowed. Groups
  of texts alike now count company sections too (roadmap 2026-0053;
  [record](docs/changes/2026-0053-the-setting-kept-from-the-companys-text.md)).
- A gazetteer of places from OpenStreetMap, built by `osm-gazetteer`,
  with `place-match` to find ads' locations in it, and `UKSOC`, a Perl
  reader for the UK's occupation coding index: experiments, which
  nothing in the pipeline uses, and which read files of their own in a
  git-ignored `local/`.
- A wash-up before the release. The worst of what it found: `chunkd`
  listened only on this machine but answered requests for any host's
  name, so a web page open in a browser here could have pointed a name
  of its own at it and read every ad and its text (DNS rebinding). It
  now refuses any host but this machine. Boilerplate's setting rule took
  "a home improvement company", "a home delivery business", "working
  from home" and "3-bed houses" as settings, which no repeated text in
  the samples says, but another sample's could. An ad whose ID isn't
  plain, such as one holding "/" or "?", had a link from `chunkd`'s
  search that didn't find it, and the view read "_" in an ID as
  Markdown. Every stage's output on the samples is unchanged, byte for
  byte.
- The lab needs Go 1.26.11, for a fix to `net/http` (GO-2026-6859) that
  `chunkd` made the lab need.
- Docs: roadmap 2026-0040, a classifier for the sections the rules can't
  place, and 2026-0063, an agency's range and a referral reward kept out
  of every fact, go from Ideas to Later. Idea 2026-0041, cheap local
  ways to place a section, is folded into 2026-0040.

## v0.8.0 (2026-11-09)

Boilerplate's verdict checked: a third of what it leaves out isn't boilerplate alone

- Boilerplate's verdict checked: `cmd/boilerplate-check` lists every
  text found as boilerplate with the rule that decided, and a judged
  sample of 450 found about a third of the boilerplate text left out
  of the embeddings isn't boilerplate alone: an employer's own account
  of the role, the setting, requirements in agencies' notices, facts.
  Its fixes are roadmap 2026-0050 to 2026-0053 (roadmap 2026-0033;
  [record](docs/changes/2026-0033-boilerplates-verdict-checked.md)).
- The Perl side's modules include DBIx::Squirrel 2.0.5 and
  Ekorn::Pipeline 0.1.2, ready for Perl code to use: run SETUP's
  `cpanm --installdeps` again to add them.
- grammar v0.5.5, which rejects a line with none of the characters
  every match needs, such as a digit for pay, before reading it:
  reading facts 6% quicker (497 ms to 466 ms over 2,000 ads), chunking
  4%, every stage's output the same, byte for byte.
- `scripts/readme-pdf.sh` refuses an output that isn't a `.pdf`: a
  document named there by mistake, as in `readme-pdf.sh README.md
  docs/PIPELINE.md`, would be written over with a PDF.

## v0.7.1 (2026-11-03)

Facts as filters, tested: a fact read right finds ads far better than embedded

- A retrieval test of facts as filters: a job title with a place or a
  work pattern, over every distinct ad, ranked with the fact embedded
  and with it as a filter, work patterns judged from a pool. Filtering
  found what was asked for far better: precision at 10 of 0.66 against
  0.31 for a place, and 0.59 against 0.39 for a work pattern, part
  time 0.90 against 0.40; remote, which the facts often misread,
  didn't help (roadmap 2026-0034;
  [record](docs/changes/2026-0034-metadata-as-filters-in-the-retrieval-test.md)).
- Roadmap 12, boilerplate's thresholds scaled to the number of ads, is
  dropped: what larger samples add is mostly boilerplate
  ([record](docs/changes/2026-0012-boilerplate-thresholds-scaled-to-the-ads-number.md)).
- Boilerplate and view divide their ads into sections, and find long
  texts alike, on every processor, rather than one: alone, boilerplate
  takes 7.1 s rather than 12.7 s and view 8.3 s rather than 13.8 s,
  and a run 12.1 s rather than 15.5 s with the stages at once, every
  stage's output the same, byte for byte (roadmap 2026-0045;
  [record](docs/changes/2026-0045-boilerplate-and-view-on-several-processors.md)).
- Wash-up: the two retrieval programs' set-up of the embedding model,
  copied from one to the other, is in one place, `jdclab.bge`.

## v0.7.0 (2026-11-03)

A run of the pipeline in 15 s rather than 114 s

- A run of the pipeline takes 41 s rather than 114 s, its stages one
  at a time, and every stage's output is the same, byte for byte, both
  timed on a quiet machine. Boilerplate and view, most of a run, take
  less than a third of the time they did, and chunking every ad 17 s
  rather than 26 s. Keys and cleaned text read ASCII from a table,
  long texts alike are compared as sorted runs of words and grouped
  once, and the job-line check is asked only of texts repeated enough
  to be judged ([record](docs/changes/2026-0059-a-faster-pipeline.md)).
- grammar v0.5.3, which keeps each rule's starts, not only the last
  one searched for, as the lab asked for: a run takes 42 s rather than
  52 s, run back to back, and heading-counts 4.3 s rather than 6.9 s.
- `pipeline run` runs the stages at once, as none reads another's
  output: a run takes about 15 s, as long as view, its slowest stage.
  Each stage takes 10% to 20% longer sharing the machine, so
  `pipeline run -serial` runs them one at a time, for timings to
  compare from run to run.

## v0.6.6 (2026-11-02)

grammar v0.5.2's faster matcher: chunking in 26 s rather than 37

- grammar v0.5.2 and scalar v0.6.5: a faster matcher, and a match's
  values made in one allocation. Reading facts and chunking take less
  than half the time they did, with 87% fewer allocations, and chunking
  every ad 26 s rather than 37 s; the whole pipeline runs in 119 s
  rather than 134 s. Every chunk, section and stage's output is the
  same, byte for byte.

## v0.6.5 (2026-11-02)

grammar v0.5.1: code assertions name what they read

- grammar v0.5.1, and Pay's and Hours' assertions name the captures
  they read, so grammar builds only those. Reading facts and chunking
  cost what they did before code assertions, and chunking every ad
  takes 2% less than with v0.5.0, its output the same, byte for byte.

## v0.6.4 (2026-11-02)

Checks in the fact grammars, with grammar's code assertions

- grammar v0.5.0 and scalar v0.6.3, and checks in the fact grammars,
  as grammar's new code assertions. Pay's rule that a figure needs a
  currency or a period is in its grammar, once, where facts and
  headings kept a copy each; every chunk is the same, byte for byte.
  Hours drops a figure over what its period holds, 24 a day, 168 a
  week, or 80 with none: 76 of 4,729 hours facts went, all misreadings,
  such as "272 hours" of leave, "2026 Hours" after a date and "0600hrs",
  and four ads' holiday lines stay in their summaries. Reading facts
  costs 8% more, and chunking every ad 4% (37.7 s to 39.2 s), as each
  assertion builds the whole match so far; grammar 2026-0024 would
  win that back.
  ([record](docs/changes/2026-0058-checks-in-the-fact-grammars.md))
- Wash-up: Hours' check read a figure only in ASCII digits, though the
  grammar matches any of Unicode's, so "٢٧٢ hours" and "２７２ hours"
  passed as plausible. It now reads figures as facts does, with one
  function, `grammars.Number`. No ad of the samples has such a figure,
  so nothing moved.

## v0.6.3 (2026-11-02)

grammar v0.4.4 and scalar v0.6.2, and fact tests that say why

- grammar v0.4.4 and scalar v0.6.2. Every chunk is the same, byte for
  byte, every stage's output unchanged, and reading facts and chunking
  take the time they did. A fact test that expects a fact and gets none
  now says why, with grammar's new `FindErr`: where the kind's grammar
  gave up and what it expected there, that the line was skipped as
  unable to hold one, or that the grammar matched and `Find` turned it
  down.

## v0.6.2 (2026-10-31)

grammar v0.4.3: chunking a quarter faster again

- grammar v0.4.3, whose matcher allocates far less, measured on the
  lab's facts before its release: reading facts is 39% faster, with 74%
  fewer allocations, and chunking 38% faster, so chunking every ad of
  the samples takes 34 s, where it took 45 s. Every chunk is the same,
  byte for byte, and every stage's output unchanged.

## v0.6.1 (2026-10-31)

Italic headings, and chunking four times faster

- The wash-up before this release, by an independent review, found
  nothing serious; each fault is fixed with a test. Pay written in
  digits other than ASCII's, which the grammars match, was read as 0:
  one ad in the samples writes its salary in bold mathematical digits,
  "£𝟑𝟎,𝟎𝟎𝟎", and now has 30,000, and its 35,000 besides. A capital
  dotted İ, as in "HYBRİD", made the new line check skip a work pattern
  the grammar would have found (none in the samples). An italic title
  made longer, "Head Chef Manager", lost what made it italic when
  joined back into one heading. And `heading_suggest.py` failed with
  ten or fewer known headings, and held matrices of over a gigabyte at
  once; it now works them out a block at a time.
- `python/bin/heading_suggest.py` suggests a kind for each heading the
  rules don't know, from the kinds of the known headings nearest it,
  embedded with `BAAI/bge-small-en-v1.5`: phrases to add to
  `headings.txt`, about four in five confident suggestions right, read
  by eye. A first try at roadmap 2026-0040's offline use.
- A heading set in italic is found as one set in bold is: blocks
  records `italic` for text all in `<em>` or `<i>` (4,723 blocks in the
  samples), and headings takes it as a cue. Since ads set notes,
  straplines and job-board codes in italic as often as headings, one
  that only italic set apart, of no known kind and over no list, is
  read as text, and a bold label in an italic line is still the
  heading. Over the samples, headings of a known kind rise from 74,646
  uses to 74,777, still 81%; ads with every heading known go from
  15,965 to 15,961, so 61%, not 62% (roadmap 2026-0026;
  [record](docs/changes/2026-0026-italic-as-a-cue-like-bold.md)).
- `chunk` and `shape` find every ad they're given in one reading of the
  run's ads, where they read it again for each: 500 ads take 3 s, not
  111 s. An ID that isn't there stops them before they write anything,
  naming every such ID.
- Chunking is about four times faster, every chunk the same: a fact
  grammar is run only over a line that could hold what it matches (62%
  of lines can hold no fact at all), and each line's facts are read once
  per ad, where the chunker read some two or three times. 2,000 ads
  chunk in 2.2 s, not 9.3 s, and every ad of the samples in 45 s, not
  128 s. Benchmarks of reading facts and of chunking, over the samples
  where they're present, measure it (roadmap 2026-0043;
  [record](docs/changes/2026-0043-read-facts-only-where-they-can-be.md)).
- grammar v0.4.2, whose `Trace` option prints a trace of a parse, rule
  by rule, so a grammar of the lab's that won't match can be watched
  rather than guessed at. Nothing in the lab uses it yet, and every
  stage's output is unchanged.
- The roadmap gains ideas 2026-0040 and 2026-0041, ways to place the
  sections the rules can't, by a model trained on those they can or by
  cheaper local means, and 2026-0042, job-board codes and straplines
  read as headings, found by roadmap 2026-0026. Next is now ordered by
  what's cheapest and widest: italic as a cue first (2026-0026,
  shipped), then the retrieval tests of facts as filters (2026-0034)
  and of boilerplate's verdict (2026-0033), then bold labels on benefit
  lines (2026-0028) and boilerplate's thresholds scaled to the ads'
  number (2026-0012), before more ads are added.

## v0.6.0 (2026-10-30)

An ad in the shape its author gave it

- The wash-up before this release, by an independent review, found
  four faults in the work since v0.5.2, each now fixed with a test:
  the bonus rule dropped pay before "plus bonus" or "with bonus" (51 ads); a
  company section's lines of facts were taken to the details as the
  job's (33 ads); requirements placed by their wording came under
  "Desirable" (about 46 ads); and a heading tag left open and ended by
  a block's end tag swallowed the text after it, and a plain-text ad's
  leading blank lines gave its first block a gap (neither in the
  samples).
- grammar v0.4.1, which gives a rule whose only text-matching part is
  one word list, beside lookarounds, the list's value: the work pattern
  grammar is one rule again, its lookahead beside its word list, where
  it had needed a rule of its own for the list. Its facts and every
  stage's output are unchanged. The fix was tested here before grammar
  committed it.
- The company's text, the employer's own words, goes with the summary,
  embedded, under its heading, where it had been left out, as the two
  work well together. Its standard half, as boilerplate, goes
  to the boilerplate chunk, as an embedded chunk's lines are checked.
  Over the samples, embedded text rises from 66.5% of the tokens to
  68.3%, the boilerplate chunk from 9.9% to 11.6%, and what's left out
  falls from 21.2% to 17.8%.
- The facts grammars no longer read "Contract" in a field's label as a
  work pattern ("Contract type: Temp to Perm" is temp to perm, not a
  contract), in 2,879 lines over the samples, nor a bonus as pay ("£250
  referral bonus", "£100 joining bonus"), in 415.
- Text repeated in a role section, under "The role" or "Job
  description", is judged as text repeated in the duties and
  requirements is: about the job, a template for it, not boilerplate.
  The role was split from the summary after the rule was written, and
  left out of it: an agency's opening line about the job ("English
  teacher required for…"), and
  employers' descriptions of the work repeated across their ads, were
  dropped as boilerplate once walls were split into sentences. A
  sentence of a wall that can be judged on its own also keeps its own
  verdict, whatever its wall's. Boilerplate falls from 18.3% of the text
  to 17.8%, and in the role from 8% to 3%.
- An ad's chunks of each kind are one chunk, however many sections it
  gives them, where the first of them stands, each section's heading a
  line over its own lines: two summaries are one, the ad's own details
  and those gathered from its other sections are one, and the
  requirements take in the desirable and those placed by their wording,
  so that "Essential", "Desirable" and "Qualifications" are their
  sub-lists. In the 20 ads of a run's view, 7 had a kind twice; none
  does now.
- The ad's title, its title field, is a chunk of its own, first and
  embedded: titles embed well alone, and until now the title was in no
  chunk at all, unless the ad wrote it again. It counts in the ad's
  tokens. A title the ad writes as a field ("Job Title: …") leaves the
  summary, so as not to be embedded twice, and is listed in the
  details.
- The details list each fact once, by its kind and values, though an ad
  states it more than once, or differently ("Full Time", "full-time"),
  and not again if its own details section lists it. A day's stop is no
  longer part of a schedule's days, so "Mon. to Fri." and "Monday to
  Friday." read as their days.
- The details list every field and fact an ad states, wherever it's
  written, as well as the lines of facts taken there: a field such as
  "Contract type: Permanent" in the summary, a working pattern in the
  role, salary in the benefits. Each stays in its own section too, and
  its text isn't repeated, so no token counts twice; facts in what the
  employer says of itself or of applying aren't the job's, and aren't
  listed. The pages and each run's view show every chunk's fields.
- Walls of text, paragraphs over 400 characters, are split into
  sentences, a line each, so the headings run into them are found
  ("… completion. The Role Reporting to the MD …", "Required Attributes
  and Experience The ideal …"), and boilerplate judges a wall's
  sentences one by one and the wall whole: a short sentence of an agency
  footer is boilerplate with the rest of it. Over the three samples,
  10,874 walls, 66 headings run in, and boilerplate 18.2% to 18.3% of
  the text (roadmap 2026-0005;
  [record](docs/changes/2026-0005-split-walls-of-text-into-sentences.md)).
- `shape` shows a job ad at each stage of the pipeline, from its HTML
  as stored to its blocks with their cues, the role headings gives each
  part, its sections and its chunks, so you can judge how it changes
  shape and find the stage where it goes wrong: `shape <ad id>`, or
  `shape -stage blocks,headings <ad id>` for some stages only. It
  runs the code as it stands. `chunk`'s ways of finding an ad, reading
  a run's boilerplate and writing chunks as text moved into packages for
  both to use, its output unchanged (roadmap 2026-0005).
- Headings and fields an ad lays out by its newlines, rather than by
  its tags, are found. An ad with any tag that lays out blocks was read
  as a browser shows it, newlines as spaces, so "Key Responsibilities"
  on a line of its own ran into the line after it, and a plain-text ad
  with one tagged footer was one paragraph, role, duties and all. Now a
  newline with text either side ends a line, unless it wraps a sentence:
  over the three samples, 2,480 more lines, and 42 more heading uses
  found, all of a known kind (roadmap 2026-0024;
  [record](docs/changes/2026-0024-keep-the-layout-an-ads-text-implies.md)).
- A list item ends at a `<br>`, `<p>` or `<div>` after its text, and
  what follows in it is lines and paragraphs of their own, so the
  headings, fields and footers ads run into their last items are found:
  an employer's "Location:", "Hours:" and closing date, written in the
  last benefit, are details again. A list never closed no longer takes
  in the rest of the ad. Over the three samples, 86 more heading uses
  found (roadmap 2026-0024).
- Blocks records a blank line before a line or paragraph, as the cue
  `gap`: two `<br>`s with nothing between, or a blank line in text laid
  out by its newlines. Nothing decides anything from it yet; it's there
  for the stages that will (roadmap 2026-0024).
- Tags left open are read as a browser reads them. A heading tag never
  closed ends at the next block, keeping its heading cue, rather than
  turning every later `<br>` into a space; bold opened in a paragraph
  ends with it, so a forgotten `</strong>` no longer makes the footer
  after it bold; and HTML's other block-level tags, such as `<aside>`
  and `<center>`, end blocks, rather than running their text into the
  next with no space (roadmap 2026-0024).
- A 9 MB build of `chunk`, left at the root by a bare
  `go build ./cmd/chunk` and committed with everything else in v0.5.0,
  is gone. `.gitignore` claimed to hide such builds but didn't; it now
  ignores any file without an extension at the root or in a program's
  folder, and MAINTAINING says to check with `go build ./...`.

## v0.5.2 (2026-10-28)

Text in its place: lists in order, unmapped text guessed, boilerplate right both ways

- Boilerplate's verdict is right more often both ways. Footers filed
  under requirements, found mostly in the repeated text that ends their
  ads and talking as footers do, are boilerplate; job lines common to
  many ads, phrased as requirements or duties, aren't. Of the lines the
  verdict takes from embedded sections, about the job fell from 45% to
  about 22% of a sample; of the templates ending ads, footers from 65%
  to about 20%. Boilerplate is 18.2% of the text, from 17.5%.
  `openings.txt` knows many more job lines' openings, which 21's guess
  uses too
  (roadmap 2026-0004; [record](docs/changes/2026-0004-make-boilerplates-verdict-right.md)).
- Text inside list items stays in the ad's order. Where an ad put
  paragraphs, headings or further lists inside a list item, up to the
  whole ad in one, some of it came out after the blocks that followed
  it, under the wrong heading: in 20 ads of the three samples, pay under
  "Why ...?" and left out as benefits, and requirements gone from their
  own heading. Now none
  (roadmap 2026-0017; [record](docs/changes/2026-0017-a-list-items-own-blocks-in-order.md)).
- One set of grammars for facts and headings: `internal/grammars`,
  which `facts` reads values with and `headings` keeps facts out of
  headings with, in place of its regexes. Headings are unchanged on the
  three samples. Facts read with the regexes' care for word boundaries:
  times are no longer read from inside a figure ("45am-5pm" from
  "745am-5pm"), and "til" joins a range; 15 fewer of 103,015 facts
  (roadmap 2026-0022; [record](docs/changes/2026-0022-one-set-of-grammars-for-facts-and-headings.md)).
- Text under headings of no known kind is placed by an educated guess
  rather than left out whole: by its lines' wording, as boilerplate,
  the advertiser's or after the apply text, as details for a label and
  its value, and otherwise as the summary. The heaviest of those
  headings are mapped, and bold lines of facts alone, or with removed
  contact details, are no longer headings. Embedded tokens rise from
  57.5% to 66.1%; headings of a known kind from 78% to 81% of uses. The
  guess is right for about four sections in five, short of the plan's
  nine in ten, and the unmapped text is 9.8% of the text, short of its
  9%: the record says why
  (roadmap 2026-0021; [record](docs/changes/2026-0021-map-whats-left.md)).
- A wash-up before the release found a regression from roadmap 2026-0021: a
  field's label naming a work pattern, "Hybrid Working" in bold, was
  taken for a line of facts and lost as a heading, so its text ran into
  the section before. It's a heading again (16 heading uses). It also
  found "We are seeking:" headings, over the job's requirements, left
  out as the advertiser's, now requirements (16 headings), and two tests
  of the boilerplate verdict that passed without the code they named.
- Pay reads more periods: "p.h.", "pw", "p/w", "p.w." and "pcm", each
  named as its period, and "p.a.", which was in the grammar but never
  matched: a form ending in a point can't be followed by a word
  boundary, so its rule now stands apart.

## v0.5.1 (2026-10-27)

Match paths checked against the grammars

- grammar v0.4.0 and scalar v0.6.1. grammar's new `CheckPath` now
  tests every path the lab reads from a match, in `internal/facts`,
  `internal/wording` and `internal/sections`, so a misspelt capture
  fails `go test` rather than reading undef silently. The pipeline's
  output is unchanged
  ([record](docs/changes/2026-0057-check-match-paths-with-checkpath.md)).
- `readme-pdf.sh` refuses the CHANGELOG and change records by their full
  path, so `changes/x.md` given from `docs/` no longer gets a PDF, as
  scalar's wash-up found in its copy of the script.
- golang.org/x/net v0.62.0, for GO-2026-6860: its HTML parser took
  quadratic time joining text nodes, so an ad with many of them could
  stall `blocks`, the view or the pages. CI's govulncheck found it
  before the release. The pipeline's output is unchanged.

## v0.5.0 (2026-10-27)

A chunker for any ad

`chunk` chunks any ad as an embedding job would take it: each chunk
with its kind, whether it's embedded, kept as metadata or left out, its
size, and what placed it, down to the phrase; as text, JSON, YAML, or
web pages of ads before and after. On the way, the ad's text is
cleaned, role is a section of its own, sub-headings before lists are
found, grammars read the facts ads state and place lines by their
wording, the title is split off the line it runs into, boilerplate is
found when it isn't word for word the same, and retrieval has a first
test. By the chunker, 57.5% of an ad's tokens are embedded. Runs now
cover the samples together, in two groups, a change to how the lab is
worked on, so a minor release.

- `chunk -pages FILE` writes web pages of the ads FILE lists, each as
  posted beside its chunks, coloured by what's done with them, with
  their size, what placed them, their fields and facts, and a bar of
  where the ad's tokens go; and an index, with why each ad is there.
  A dozen, showing where chunking does well and badly, are kept in the
  private data store (roadmap 2026-0018, was 20). With them, roadmap 2026-0018, a
  chunker for any ad, is done: by it, 57.5% of an ad's tokens are
  embedded, the rest facts, notices, the employer's pitch and text
  still to map (roadmap 2026-0018;
  [record](docs/changes/2026-0018-a-chunker-for-any-ad.md)).
- The ad's title run into the rest of its line is split off, as a
  repeat: "General Foreman Responsibilities:" is the title, then the
  heading; "Electrician (Permanent)" and "Support Worker - Hull £12.93
  ph" the title, then a line of facts. A heading of no known kind after
  the title, "Oldham" of "Head Chef - Oldham", is the ad's subtitle,
  text in its section, not an unmapped heading over what follows. On
  the three samples, 4,947 titles are split off; distinct headings fall
  from 24,735 to 23,125; ads with every heading known rise from 54% to
  56%, and ads with an unmapped section fall from 46% to 44% (roadmap
  2026-0018, was idea 15). Its wash-up found the title split off a title made
  longer ("Head Chef Manager"), a sentence after a comma, and a label
  cleaning added; labels over lists ("You:") taken for subtitles; bold
  titles in brackets left whole where plain ones split; and, on the
  pages, an ad's unclosed tags spilling into the rest of the page, in
  9 ads, and shares adding up to more than 100%. Each is fixed, with a
  test.
- Faults found in the wash-up, each now with a test:
  - A bold lead in emphasis marks, "\*Recommend a friend\*", was read
    twice: its line lost the opening mark as a bullet, so the lead no
    longer started it, and the line kept the lead's words as well as
    making them a heading. The view's check had 11 ads with text in no
    section; it has none again.
  - "£25-28k" was pay from £25 to £28,000: the top figure's k is now
    the bottom's too. "12 hours per day" was 12 hours a week, and
    "24h support" was hours; "£12.50/hr" and "£14 per hr" were pay a
    year.
  - A line whose only facts were work patterns, with two other words,
    such as "Contract administration" or "Remote team", was a line of
    facts, and left the embedded chunks: now the other words must be
    set apart, as in "Leeds | Permanent".
  - A pay symbol before a heading with a figure in it, "💷 What we offer
    in 2025", made it a Pay field: pay's figure must now open the text.
    7 lines are text again.
  - Cleaning deleted an acute accent or backtick used as an apostrophe,
    making "don´t" "dont", and the degree sign, making "30°C" "30C".
  - `pipeline run` would have joined the last ad of a sample with no
    final line break to the first of the next.
  - The view's check reported text as lost when an ad's sections held
    all of it and more, and when full-width letters had been cleaned.
  - "Duties required" is a heading of responsibilities.

- Lines placed by their wording: a summary's lines and a role's list
  items that open as requirements ("Experience of…", "Must have…"),
  responsibilities ("Conduct…", "Responsible for…") or benefits ("Free
  parking", "33 days holiday") go to a chunk of that kind, read by a
  grammar over `internal/wording/openings.txt`. On the three samples,
  8,524 lines move, in 13% of ads (roadmap 2026-0018, was 19).
- Facts read by grammar: pay, hours, work pattern, schedule and a UK
  postcode, each with its values, `internal/facts` having a grammar
  for each. `chunk` takes lines of facts out of the chunks that would
  embed them into a details chunk of facts ("50,000pa + excellent
  bonus" is pay of 50,000 a year), and reads the facts in details
  chunks' own lines. On the three samples, lines of facts come out of
  25% of ads. A known label and " - " is a field, as with a colon
  (roadmap 2026-0007, with ideas 2026-0013 and 2026-0014;
  [record](docs/changes/2026-0007-facts-from-the-details.md)).
- A short plain line with a section's phrase, before a list, starts
  that section: sub-headings such as "Highly Desirable", "Essential
  Experience & Qualifications" and "Key Skills". On the three samples,
  4,111 more lines start sections, responsibilities are found in 60%
  of ads, from 53%, and the summary falls to 17% of the text (roadmap 2026-0006, done in roadmap 2026-0018).
- Role is a kind of section of its own: what the job is, under "About
  the role", "Job description" and the like, apart from the summary,
  the ad's opening and its introductions. On the three samples, role
  is 9% of the text, and the summary falls from 28% to 19%.
- An ad's text is cleaned for every stage after blocks, the ad kept as
  received: a symbol that opens a line and stands for one thing becomes
  its English label when a value follows ("📍 Leeds" is "Location:
  Leeds", a field); lines opening with the same symbol, or with a
  plain-text bullet, `*` or `-`, are a list;
  other emoji, bullets and invisible characters go; quotes and dashes
  become ASCII, an em dash " -- ". On the three samples, 32,767 lines
  become list items and 554 more fields are read; `headings.Key` parts
  words at a typographic dash, as at a hyphen (roadmap 2026-0018).
- `chunk` prints any ad's chunks, as an embedding job would take them:
  each section with its kind, whether to embed it, keep it as metadata
  or leave it out, about how many tokens it is, and what placed it,
  down to the phrase in `headings.txt` and any it outranked. Given an
  ID in a run's ads, a file of HTML or standard input; text to read,
  JSON with `-json` for programs, or YAML with `-yaml` for people,
  each chunk's text a block of its lines. Boilerplate found in
  embedded chunks, and the text of unmapped sections, are gathered into
  a boilerplate chunk of their own, left out but in sight, each line
  with where it was (roadmap 2026-0018;
  [record](docs/changes/2026-0018-a-chunker-for-any-ad.md)).
- A first test of retrieval: `cmd/retrieval-set` builds it from a run,
  5,000 ads with the texts each representation embeds and 50 job
  titles as queries, and `python/bin/retrieval_eval.py` scores it with
  BGE. For finding ads for a job by its title, the whole ad and the ad
  without boilerplate score the same (precision at 10 0.82), for 16%
  fewer tokens; the summary alone 0.77, a vector for each section 0.78,
  and the sections that describe the job alone 0.61. Titles are a
  narrow test: it can't show whether boilerplate's verdict is right
  (roadmap 2026-0010;
  [record](docs/changes/2026-0010-a-first-retrieval-test.md)).
- Boilerplate is found when it isn't word for word the same: with the
  ad's own title or place written in, as placeholders, or, in texts of
  20 words or more, with a few words changed, by their runs of five
  words. On the three samples together it's 17.6% of the text, from
  15.8%, and 10% of summaries, from 7%; short lines are matched only
  as written, as alike they're more often about the job. The view's
  ads keep their places: sixteen are always the first by the hash
  (roadmap 2026-0003;
  [record](docs/changes/2026-0003-find-near-duplicate-boilerplate.md)).
- `pipeline run` runs every stage once, on all the samples together,
  in place of each sample and `all`: a run's tables are in
  `data/runs/RUN/STAGE/`, with the samples it read in `samples.txt`. A
  run's name can have a folder, so runs keep to two groups: `latest`,
  for where the pipeline stands, and `claude/NAME`, such as
  `claude/before`, for comparing a change. `compare` warns when two
  runs read different samples. A stage's program still runs on one
  sample by hand.
- Each run writes 20 of its ads in their chunked form, to read by eye:
  `view/ads.md`, each ad's chunks as `chunk` makes them, with each
  chunk's kind, heading, use, size and what placed it, and the
  boilerplate gathered at the end. The ads are the same in every run,
  so a diff of two runs' views shows what a change did, ad by ad. It
  also checks every ad's text is in its sections, in the ad's order:
  none is lost, but 20 ads of the three samples have text out of order
  (roadmap 2026-0016;
  [record](docs/changes/2026-0016-a-readable-view-of-chunked-ads.md)).

## v0.4.0 (2026-10-27)

Times and shift patterns kept out of headings

Bold times of day and patterns of work, which are facts about the
job, are no longer taken for headings, and headings about shifts start
details sections. The lab gains a third sample, of 21,000 ads, on
which the rules hold, and `pipeline run` times each stage. The
CHANGELOG and change records no longer get PDFs, a change to how the
lab is worked on, so a minor release.

- The conversion reads exports holding control characters. XML 1.0
  forbids characters such as U+0002, but MySQL's `--xml` writes them
  as they are, and Go's decoder refused the whole export. They now
  come through to the JSON Lines unchanged; earlier exports convert
  exactly as before.
- `pipeline run` ends with how each stage ran on each sample: its time
  on the clock and on the processors, ads per second, and peak memory,
  kept too in the run's `timings.tsv`. It builds the stages once,
  instead of with `go run` each time, so the timings leave out
  compiling.
- Bold times of day, such as "- 2pm to 10pm" or "Monday to Friday,
  8:00am - 5:00pm", are no longer headings: 500 of 95,174 heading uses
  across the three samples, each of which had started a section of its
  own, most of them unmapped. A bare range of hours, such as "8-5",
  counts as a time beside a range of days, M-F among them, and
  "9-5pm" implies am (roadmap 2026-0002;
  [record](docs/changes/2026-0002-stop-shift-times-passing-as-headings.md)).
- Bold patterns of work are no longer headings either: a rota ("4 on 4
  off") or days or nights beside a range of days ("Monday - Friday
  (Days)"), unless it ends in a colon and heads what follows. Taken
  for headings, they started unmapped sections that swallowed the
  location, the pay or the opening summary under them. Headings about
  shifts ("Shifts Available:", "Night Shift", "Rotation:") now start
  details sections, not unmapped ones. Across the three samples,
  headings of a known kind rise from 76% to 77% of uses, and ads with
  every heading known from 13,672 to 13,882. A heading with both a
  shift word and a summary phrase now goes to details, as in
  "Production Supervisor – Nights The Role", the ad's title run into
  a heading: a handful of uses.
- The CHANGELOG and change records no longer get PDFs: they're read
  as Markdown, on GitHub or in an editor. `readme-pdf.sh` builds the
  other five documents' PDFs, and refuses these.
- A wash-up before the release found two faults in the new rules and
  fixed them. "Shift" alone among the details phrases took job titles
  for details headings ("Shift Quality Inspector", "HGV Technician
  Shift Supervisor – Leeds"): 59 headings, back to unmapped now that
  the phrases name shift headings ("day shift", "shift times"). And
  "Mon - Fri 7-3 Days", "Mon-Fri 8 till 5" and "4ON4OFF" still passed
  as headings, while "Monmouth to Sunderland" was read as a range of
  days. Ad counts in `pipeline run` no longer read each sample whole,
  or miss a last line without a newline.

## v0.3.5 (2026-10-27)

The rules checked on a second sample

The lab's rules for headings and sections, tuned on its first sample,
now hold on the second too, and the lab takes up three releases of
grammar, two of them with features the lab's own use asked for. No
change to how the lab is set up or worked on, so a patch release.

- The rules hold on the second sample. Headings of a known kind there
  rose from 73% of uses to 76%, as on the first (now 77%), and unmapped
  text fell from 16% to 13%, with new phrases and field labels and two
  rule changes. "OR", "and", "Either:" or "Plus:" alone in bold no
  longer start a section. A bold line ending in a colon can have up to
  20 words, as such lines introduce lists. Boilerplate on the second
  sample fell from 13.3% to 12.5%: some job text had been counted as
  boilerplate only because it sat in unmapped sections, but some
  benefits and application text is now filed under requirements. And
  "legal" alone is no longer a phrase, so a heading such as "The
  successful Legal Secretary will have:" isn't taken for a legal notice:
  a rule written `phrases => kind` leaves the kind's name out
  (roadmap 2026-0001; [record](docs/changes/2026-0001-check-the-rules-on-a-second-sample.md)).
- grammar v0.3.2, with `Overlap` and `Outermost`, both suggested from
  the lab's use: phrases in a heading that overlap now all count, so
  "To succeed in this role, you will need:" is requirements rather than
  responsibilities (six headings, 22 uses), while one wholly inside a
  longer one still doesn't, so "Company Profile" stays company
  ([record](docs/changes/2026-0056-try-overlap-and-take-up-grammar-v0.3.2.md)).
- grammar v0.3.1, whose `MapOnly` option reads a rule written
  `phrases => kind` without making the kind a phrase, as the lab asked
  for legal's rule. `internal/sections` now uses it, in place of reading
  its rules twice; the pipeline's output is unchanged
  ([record](docs/changes/2026-0055-take-up-grammar-v0.3.1-and-read-headings-with-maponly.md)).
- grammar v0.3.0, which changes nothing in grammar itself but brings
  scalar from v0.5.9 to v0.6.0 (long numbers keep their digits, and `%`
  and `++` follow Perl further). The pipeline's output is unchanged
  ([record](docs/changes/2026-0054-take-up-grammar-v0.3.0-and-scalar-v0.6.0.md)).
- A wash-up before the release found only small things, none changing
  the pipeline's output: a test that never reached the code it named,
  a check made twice, and a stale comment and note.

## v0.3.4 (2026-10-26)

A numbered roadmap, and a record of each change

The roadmap numbers its items and keeps ideas, each planned change
keeps a record of how it went, and the lab takes up grammar v0.2.4.
These change how the lab is worked on, which would usually make this
v0.4.0, but they change documents and none of the lab's code, so it's
a patch release, as v0.3.1 was.

- The roadmap numbers its items, and has a fourth group, Ideas, after
  Later, for what might be done, or never, kept so it isn't lost. A
  number stays with its item as it moves between groups and is never
  used again, so an item can be named by number, in pruning and in the
  CHANGELOG ("(roadmap 7)"). Later now means meant to be done, but not
  yet planned. Wash-ups prune the ideas.
- Each planned change keeps a record in
  [docs/changes/](docs/changes/README.md), opened when work starts: the
  plan as it was written, then what happened, with changes from the
  plan, measurements, and what was tried and reverted. The roadmap's
  Now items keep a paragraph and a link to theirs, and the CHANGELOG
  links to it when the change ships.
- grammar v0.2.4, whose limit errors from `ParseErr` say where they
  stopped; the lab doesn't call it, and the pipeline's output is
  unchanged. It still needs scalar v0.5.9.
- A wash-up before the release found PIPELINE.md still saying each
  gap's plan was in the roadmap, after two had moved into change
  records; it now says where to find each.

## v0.3.3 (2026-10-26)

Inline::Python from CPAN

The optional Perl setup gets shorter, and the lab takes up grammar
v0.2.2. A change to how the lab is set up would usually make this
v0.4.0, but this one only shortens an optional step and changes no
code, so it's a patch release.

- Setup installs Inline::Python 0.59 straight from CPAN: it carries the
  macOS fix that 0.58 had to be patched with by hand, so one `cpanm`
  command now installs all the lab's Perl modules.
- grammar v0.2.2, which changes nothing in grammar itself but brings
  scalar from v0.5.7 to v0.5.9 (faster substitution with replacement
  strings). The pipeline's output is unchanged.
- A wash-up before the release found MAINTAINING.md re-running
  `cpanm --installdeps` without `INLINE_PYTHON_EXECUTABLE`. That command
  now upgrades a 0.58, and with direnv off it would have built
  Inline::Python against Homebrew's Python rather than the venv's. It
  now uses SETUP.md's command.

## v0.3.2 (2026-10-25)

Now holds three at most

The roadmap's Now is capped, as grammar's and scalar's now are, and the
lab follows grammar's documentation-only patch release.

- The roadmap's Now holds three items at most, so it stays a queue to
  pull from.
- grammar v0.2.1, which changes only its documentation. It still asks
  for scalar v0.5.7, so jdc-lab stays on that; scalar v0.5.8 is
  documentation only too. The pipeline's output is unchanged.
- A wash-up before the release found only a sentence in
  docs/MAINTAINING.md left broken mid-line by an edit; it's mended.

## v0.3.1 (2026-10-25)

A roadmap

The lab's plans are now public, in a roadmap beside the CHANGELOG and
the README. It changes how the lab is worked on, which would usually
make this v0.4.0, but it adds and moves documents and changes no code,
so it's a patch release.

- A roadmap. ROADMAP.md says what the lab means to do, and why, in Now,
  Next and Later, each item naming the question it serves: structure,
  metadata, taxonomies, embeddings, search or deployment. It's the
  future to go with the CHANGELOG's past and the README's present. The
  plans for the pipeline's known gaps move into it word for word, and
  PIPELINE.md's Known gaps link to them. TODO.md stays for the next
  session's tasks, which come first, and never reaches `main`.
- A wash-up before the release, of documents alone, as no code changed.
  The roadmap's opening called every item "next", Later's ideas
  included, and gave readers a rule meant for whoever maintains it;
  it's rewritten, and every relative link and anchor in the documents
  was checked after so many headings moved.

## v0.3.0 (2026-10-25)

Samples, runs, and releases from develop

The pipeline's figures now come from two samples of ads, and a tool
runs every stage on them and shows what a change moved, so the
pipeline can be improved without losing ground on either. The lab now
works as grammar and scalar do, with work on `develop` and releases on
`main`.

- grammar v0.2.0 (and scalar v0.5.7 with it). `internal/sections`
  takes each kind's rank from the phrase list's `Canonicals`, rather
  than reading `headings.txt` a second time with its own idea of the
  format, and `All` takes its kinds with `ToAll`, no longer reaching
  into scalar. Its sections are the same as before.
- Samples and runs. Each export is a sample of its own,
  `data/ingestion/ads-DATE.jsonl`, named by its date. `cmd/pipeline run
  NAME` runs every stage on every sample, and on all of them together,
  into `data/runs/NAME/`; `cmd/pipeline compare BEFORE AFTER` shows how
  each sample's figures moved, and which headings a change mapped or
  unmapped. docs/PIPELINE.md's way of improving the pipeline uses them,
  and its figures are for both samples: a second, of 5,000 ads leaning
  towards vehicle jobs, joins the first.
- Branches and releases, as in grammar and scalar. Work happens on
  `develop`, where CI runs on every push, and `main` is the latest
  release, moved only by a fast-forward at a release, and protected.
  `TODO.md` lives on `develop` and never reaches `main`, and the plans
  for the pipeline's known gaps, which were in it, are now in
  docs/PIPELINE.md, word for word, beside the gaps. CI now runs the
  Go checks and tests (gofmt, vet, the race detector, govulncheck) as
  well as the secret scan. docs/MAINTAINING.md has the branches and the
  release steps.
- The README says why the lab is public: it's for learning as much as
  research, so its code, method and findings are open, while the job
  ads it reads, which aren't ours to publish, and the detailed results
  drawn from them are kept privately. `data` can be a link to such a
  private store. Where it stands now describes the pipeline and its
  figures, and is kept current with every change.
- A wash-up before the release. It found and fixed
  `cmd/pipeline compare` stopping at the first sample in only one of
  the two runs, which the first new export would have hit, so no sample
  after it was compared, and skipping without a word any sample gone
  from the second run; and 15 of 717 headings starting "why" filed by a
  phrase inside them, such as "Why you'll love this role" as
  responsibilities and "Why should you apply?" as apply, when they're
  benefits. Only the second sample's figures moved, and only apply's
  boilerplate, from 40% to 41%. Smaller: `cmd/heading-counts` ended a
  summary line with spaces.

## v0.2.0 (2026-10-25)

From job ads to sections and boilerplate

The first work on real job ads: a pipeline, in Go, that splits each ad
into blocks, finds its headings and fields, divides it into sections,
and finds the boilerplate ads repeat whatever the job, all measured on
a sample of ads and described in docs/PIPELINE.md.

- Job ads in, as JSON Lines. `cmd/xml-to-jsonl` converts a MySQL
  `--xml` export of job ads into one JSON object per ad, with the lab's
  own field names, for every language to read.
- Job ads split into blocks. `cmd/blocks` splits each ad's HTML into
  the paragraphs, lines and lists a reader sees, keeping their text as
  written, with cues from the markup, such as text that is all bold.
  Ads in plain text are laid out by their newlines. Deciding which
  blocks are headings is left to the next step.
- Headings and fields found. `internal/headings` gives each block a
  role: a heading, a field such as "Salary: £30,000", a repeat of the
  ad's title or location, or text. `cmd/heading-counts` counts how many
  ads use each heading and field label.
- Sections. `internal/sections` divides an ad into its summary,
  responsibilities, requirements, desirable, benefits, company, apply,
  legal and details sections, by the phrases in its headings. A heading
  of no known kind starts an unmapped section, so what's left to map
  shows. The phrases are data, synonym rules in the format
  Elasticsearch and Solr use, read with a `grammar` word list.
  `cmd/sections` measures how well they cover the ads, and lists the
  headings they miss.
- Boilerplate. `internal/boilerplate` finds text that ads repeat
  whatever the job, word for word in ads for different jobs, counting
  similar titles as one job so that a job posted in many places isn't
  taken for boilerplate. Repeated text mostly in the sections that
  describe the job is a template for it instead, unless it's so
  widespread that it says nothing about any job. `cmd/boilerplate`
  measures how much of each kind of section is boilerplate.
- How it works, written down. `docs/PIPELINE.md` describes the flow
  from export to boilerplate: each stage, how to run it, what it
  decides and why, what it measured, and what it doesn't do yet, and
  how to improve each stage from the tables it writes. `cmd/heading-uses`
  shows how the ads use any one heading.
- A wash-up before the release. Among smaller things, it found and
  fixed a crash in `cmd/heading-counts` on a file with no ads; blocks
  put out of order by a stray `</li>` or `</ul>`, or by a heading tag
  inside a list item; a title with no words being grouped with every
  other when finding boilerplate; and sections started by a plain line
  going uncounted when the same ad had the same heading in bold. Only
  the last changed a figure on the sample: 952 lines start a section by
  name, not 950. The programs now share one way of reading ads, and
  their errors say which ad.
- Go does most of the work. Python stays for what needs its
  machine-learning tools: evaluating models, exporting them to ONNX,
  and notebooks.
- Type checking. ty, pinned in the venv, checks the Python code's
  annotations, and `test-all.sh` fails on a type error as on a failing
  test.

## v0.1.0 (2026-10-24)

The lab's foundations

One repository for Python and Go, with Perl as an optional extra, ready
for the retrieval experiments to come.

- Three languages, one environment. Each language has its own folders
  for programs, shared code and tests. A direnv `.envrc` sets up the
  venv, perlbrew's Perl and gvm's Go on entering the folder.
- ONNX Runtime from every language. A small cosine-similarity model,
  built in Python, runs from Python, from Go through `onnxruntime_go`,
  and from Perl through Inline::Python. The tests hold all three to the
  same scores.
- Tests and style. pytest and ruff for Python; `go test`, `go vet` and
  `gofmt` for Go; Test2 with `yath`, Perl::Critic and Perl::Tidy for
  Perl. `scripts/test-all.sh` runs every language that's set up.
- Docs. The README, `docs/SETUP.md` (from nothing to a working lab) and
  `docs/MAINTAINING.md` (working on it).
- Hygiene. Signed commits, gitleaks on every push, and nothing private
  in the repository.
