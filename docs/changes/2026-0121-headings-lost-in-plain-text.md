# 2026-0121. Headings lost when an ad is pasted as plain text

**Status:** shipped in v0.16.1

**Decisions:** D1 settled: both; rules read plain text's headings by
how they stand, and the try page sends better input.

**Origin:** a TODO task from the lab's own session (jdc-lab
1e476b147f6558cb8b0f5510460e1143bf6de41f)

**Started:** 2026-12-16, in dda5aaf3162743ca453a50fef37778bd9764c59f

**Finished:** 2026-12-16

## Decisions

- [x] **D1.** Should the rules take such a line as a heading (a short
  line, with no full stop, between lists or before one, whose words are
  a known heading's), or should the try page and callers send HTML?
  **Settled: both,** on 2026-12-16, once the count showed that about
  8.8 percent of real ads come with no list and no bold either. The
  maintainer gave the cues for unmarked text:

  - a short line, not ending in a full stop, followed by blank lines
    and more text, could be a heading; more surely if it has "&" for
    "and", is in title case or capitals, or matches the rules for
    headings;
  - a short line ending in a colon could be a heading if it matches
    those rules, or a paragraph of prose follows it, though it may also
    introduce a list;
  - a line that opens with a mark (a number or letter, bare, in
    brackets, or before a full stop or closing bracket, a dash, a
    hyphen, a bullet, an asterisk, or another such symbol) is probably
    a list's item, more surely if the next line opens the same way;
  - a short line ending in a full stop is a sentence, unless it's a
    list's item.

  The try page, for its part, pastes an ad copied from a web page as
  its HTML, and sends plain text with its lines and blank lines kept.

  Reviewing the first version, the maintainer added two more: a
  heading may have its text straight after it, with no blank line
  between; and short lines unterminated by punctuation after a block
  ending in a colon are a list's items, not headings (as in a care
  home's ad of the 2026-12-01 sample, pasted). And a
  numbered item shouldn't show two marks.

  Then, pasting the example ad's text into the try page, "Skills &
  Experience" was still missed: in a paragraph a line, as HTML copied
  from a page or the old try page gives it, no line is set off by blank
  lines. The maintainer asked that a line that is one of our headings
  be taken as one however it stands, its unbulleted lines after it
  kept as they are. It was one: "skills and experience" is a phrase of
  requirements, but the line's key kept its "&", so it never matched.

  And dividing the requirements with a "Desirable Skills" line, its
  items unbulleted and with no blank line before it, the line wasn't
  taken: it's two phrases, "desirable" and "skills", not one. The
  maintainer asked for the standard "Desirable" subheading there, the
  items under it read as prose. A Responsibilities subheading made only
  over a bulleted list, its unbulleted lines reading as the role's
  text, he judged right as it is.

  Last, seeing the 2026-12-01 sample's run, he settled capitals: text
  in capitals is read as any other text, by the same tests for
  headings, and its capitals count for nothing.

## The plan

**What:** pasted as plain text into `sieved -try`'s page, an ad loses
headings that only its markup made headings. Found by hand: in the ad
in `data/runs/latest/ads.jsonl` whose HTML opens "Software Developer -
Python (Contract)", the four lines after "Skills & Experience" go to
role, and only its last two to requirements. Its HTML is placed right,
under "Essential", by chunkd and `sieved` alike.

**Why:** callers may send text, not HTML; the try page turns each line
of pasted text into a paragraph, with no bold, so a heading known only
by its bold is a plain line.

**What's known:** reproduced through a local `sieved` (strip the tags,
keep line breaks and list items as lines, wrap each line in `<p>` as
the try page's `asHTML` does). "Responsibilities" is still taken as a
heading in the text version; "Skills & Experience", a line between two
lists, isn't.

**Steps:**

1. Open a record (2026-0121, the next id) with the plan.
2. Count over every ad of the latest run, the HTML stripped as above
   against the HTML itself, how many lines change chunk, and which
   headings were lost; save the before and after runs.
3. Decide with Iain whether the rules should take such a line as a
   heading (a short line, with no full stop, between lists or before
   one, whose words are a known heading's), or the try page and callers
   should send HTML; if rules, a failing test first, and a pipeline
   compare showing what else moved.

**Done when:** the count is in the record, the decision is made, and,
if it's a fix, this ad's text version places "Skills & Experience"'s
lines in requirements.

## What happened

- **Measurements.** Every ad of the latest run (29,597) was sieved
  twice by a scratch program: as its HTML, and as the text a reader
  would copy from it, each line a paragraph, as the try page's `asHTML`
  makes it. A line is matched across the two by its text; one that
  changes kind has moved. The outputs are in the private data store, in
  `runs/claude/plaintext-before-rules` and `runs/claude/plaintext-before`.
  The old rules read a paragraph a line and text laid out by its lines
  alike: the second form gave the same lines, byte for byte, from a
  clean worktree at the start commit.

  | | Rules alone | With the classifier |
  |---|---|---|
  | Ads with a line moved | 18,366 (62%) | 14,561 (49%) |
  | Lines moved | 108,519 of 775,557 (14.0%) | 81,507 (10.5%) |
  | Lines with no match in the text version | 26,811 | 26,811 |

  The commonest moves, with the classifier: requirements to role
  (14,863), role to summary (12,996), benefits to requirements (8,863),
  benefits to role (7,944) and requirements to summary (7,747). Rules
  alone, uncategorised to summary leads (21,672). The classifier keeps
  the example ad's text version as it was: "Skills & Experience" and
  the four lines after it in role. The
  headings most often lost are an employer's own, repeated across its
  ads (one employer's four, in about 575 ads each),
  then the ordinary ones: "Essential requirements" (262), "Benefits:"
  (198), "Desirable experience" (188), "Skills & Experience" (133).

- **The cause is the lists as much as the bold.** The rule that would
  take "Skills & Experience" as a heading, `beforeList` in
  internal/sections, takes a short line with a kind's phrase only
  before a list's item; pasted text has no lists, so it never fires.
  Only a line that is exactly a kind's phrase ("Responsibilities") is
  still taken, by `Named`.

- **Real ads arrive like this too.** Of the run's ads, 2,599 (8.8%)
  have no list and no bold or heading tag, only paragraphs and breaks;
  3 have no tags at all.

- **Outcome:** done when is met. The example ad's text, pasted, places
  "Skills & Experience" and its six lines in requirements, as its HTML
  does.

- **What was built.** Each of the maintainer's cues, as it now stands:

  - *Marks* (internal/clean): "+", ">", "–" and "—" before a space join
    "*" and "-" as bullets, and an item's number or letter ("1.", "1)",
    "(1)", "a)", "(a)", "a.") marks an item, each standing for its kind,
    so that "1." and "2." are the same mark. Lines in a row with the
    same mark are a list, as before. A number has at most two figures,
    so "2026." is a year; "1.5 days" has no space; a capital before a
    full stop is an initial ("A. N. Other"). The number or letter stays
    in the text: it's the ad's own, and the view's check of text lost
    found 70 ads missing it when it went.
  - *Headings* (internal/headings, internal/sections): in an ad whose
    markup marks no heading, a line set off by blank lines, past the
    ad's header, short and not a sentence, is a heading if it has "&"
    or is in title case (two words or more, none with a
    figure, the last capitalised, as a title's always is), and has no
    mark of its own; otherwise it's marked `alone`, and sections takes it if
    it's short and has a kind's phrase, as it did before a list.
  - *Lines straight after:* a line with a blank line before it and its
    lines straight after is a heading by its look alone ("&" or title
    case), unless the next line is in title case too, as a
    list's items often are ("Free Parking" over "Pension Scheme"). Its
    words alone don't make it one: the first item of a list with no
    marks often has a kind's phrase ("Experience with databases").
  - *Known headings by name:* a plain line that is exactly a kind's
    phrase starts its section in any ad, however it stands, as before;
    now with "&" read as "and", so "Skills & Experience" is
    "skills and experience". And in an ad with no markup, past its
    header and not in a list a colon introduced, a short line that
    isn't a sentence and is wholly of headings' phrases, its other
    words only joiners ("and", "&", "or", "of", "the", "your", "our"),
    is a heading however it stands: "Desirable Skills" heads the
    desirable, but "Excellent communication skills" is an item. Of 20
    common benefits headings tried this way, only "Employee Benefits"
    was missed ("employee" is in no phrase); it heads 83 of the run's
    ads, in bold, and is now a phrase of benefits.
  - *Colons:* a short line ending in a colon was already a heading,
    with or without markup. What follows a block ending in a colon is
    the list it introduced, however it stands, until a sentence (a
    full stop or an exclamation mark) or a list ends it: no line in it
    is a heading by how it stands.
  - *A numbered item's mark:* an item that opens with its own number or
    letter shows it alone in its chunk, "1. Right to work in the uk",
    not after an item's "- " too.
  - *Full stops:* a line ending in one was already no heading.
  - *The try page and chunkd's page* keep pasted text's lines and blank
    lines, rather than making each line a paragraph; the try page
    pastes the clipboard's HTML where the browser offers it.

- **Changes from the plan,** and why. Three refinements, each forced by
  the count. A line with a blank line after it was first enough, but
  that took the last item of every list laid out by its lines; a line
  set off on both sides is the cue. A paragraph a line, as HTML has it,
  was first read the same way, but set every one of its lines off, so
  only text laid out by blank lines has such headings. And a run of
  short lines set off alike is a list, a paragraph each ("Career
  Development", "Pension Scheme"): first taken as headings, 18,062 of
  the 32,853 headings new in the pasted text weren't headings in the
  HTML; with the run excluded, 4,924 of 17,908. Last, the run of real
  ads showed "📧 Send your CV to us at" taken as a heading, its
  address gone in cleaning: a title ends on a capital, and a line with
  a mark is an item, so it's neither now. And the sample's run showed
  "MULTIPLE SHIFTS AVAILABLE", set off in capitals, taken as a heading,
  so the pay line under it went to the summary, embedded, rather than
  to the details. The maintainer settled it: capitals are read as any
  other text, by the same tests for headings, and count for nothing
  themselves. "WHAT WE OFFER" is still a heading, by its words. So,
  as it happens, is "MULTIPLE SHIFTS AVAILABLE": standing alone, its
  "shifts" is a details phrase, and pay under a details heading is
  prose for the summary (2026-0070), so that line stays where it went.
  The rules work as written there; it's the one ad of the sample's
  whose details are left with facts and no text.

- **Measurements after,** the text pasted as the try page now sends it,
  a blank line between blocks and a newline between a list's items:

  | | Before, rules alone | After, rules alone | After, with the classifier |
  |---|---|---|---|
  | Ads with a line moved | 18,366 (62%) | 16,608 (56%) | 12,013 (41%) |
  | Lines moved | 108,519 (14.0%) | 74,798 (9.7%) | 49,515 (6.4%) |
  | Lines with no match in the text version | 26,811 | 31,683 | 31,683 |

  Of the headings new in the pasted text, measured before the wash-up's
  two fixes, 12,984 (72 percent) are the
  HTML's too. The rest, and about 6,000 lines taken as headings, are
  why more lines go unmatched: a short line in title case set off on
  its own in an ad with no markup can't be told from a heading by its
  look alone. Before, with the classifier: 81,507 lines moved (10.5%).
  Sent a paragraph a line, as the try page sent it before, 95,615 lines
  move (12.3%), by rules alone (95,566 after the wash-up): the known headings by name and the
  lines wholly of headings' phrases, which don't need blank lines.

- **The sample, the share, the service and the time.** Of the
  2026-12-01 sample's 1,597 ads, 36 changed their chunks' text: "+"
  lists, numbered items under "Essential", "Employee Benefits:" and
  "Skills & Experience" headings taken, and lines straight after a
  heading. Over every ad, with the classifier, 81.3% of tokens
  embedded, as at v0.16.0, in 205,899 chunks (205,823), with 86,691
  facts listed (86,694). `sieved` gave chunkd's chunks for the run's
  first 500 ads, all 500. Timed by `sieve-figures` over those ads,
  today's build and v0.16.0's, interleaved, take the same time with
  the classifier, one ad a request: medians of 8.4 and 8.6 ms against
  8.2 and 8.4, at a load of 3.7 to 4.6. Rules alone, an ad takes 1.2
  ms at the median, as at v0.16.0.

- **Real ads** (`pipeline compare claude/before-0121 claude/after-0121`):
  484 more headings (95,639 to 96,123), 105 fewer ads with none (3,165
  to 3,060), 105 more lists (78,968 to 79,073), from "+" and numbered
  lines; headings of a known kind still 83 percent of their uses;
  boilerplate and the view unchanged. Of the 25 headings newly
  unmapped (41 before the wash-up's two fixes, which took the
  employer's "Join … as a Room Leader!" out), most are real ones of no
  known kind, as "Your Expertise", "What We Value" and "The Structural
  Engineer Role". One is a label whose value wraps to the next line
  ("Industries Considered: Automotive, …"); before the fixes, it and
  one ad's price schedule in capitals moved no line.

- **Judged blind, before and after.** The 36 ads of the 2026-12-01
  sample whose chunks changed were judged blind, each ad's chunks
  before and after shown in a random order. The first round favoured
  after in 17, before in 10, and neither in 9. Two causes ran through
  the losses, and the wash-up fixed both: a title-case line ending in
  "!" was taken as a heading because lines followed it, so a sentence
  is now no plain heading; and a heading joining requirements' and
  benefits' phrases ("Experience & Training") took benefits from
  "training". A rule taking any joined heading's first phrase was
  tried first, and moved about 400 "Pay & Benefits" headings to the
  details, so it was narrowed to headings whose phrases are only
  requirements' and benefits': 85 headings over 84 ads, each from
  benefits to requirements, and each right. Judged again, 35 ads
  (one no longer changed): after in 20, before in 4, neither in 11.
  The four losses are single lines: a keywords line, one line under
  "Experience & Training", the welder's pay line (above), and a line
  under "Hours & Working Pattern". Of the 2026-12-01 sample's
  1,597 ads, 8 changed their chunks' text, each from a new list.

