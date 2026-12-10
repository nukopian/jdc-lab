# 2026-0088. All pay in the benefits

**Status:** shipped in v0.11.0

**Decisions:** D1 settled: every line of pay is the benefits, embedded, its figures still facts in the details.

**Origin:** roadmap 2026-0088, from the maintainer's reading of an ad of the samples on 2026-12-09

**Started:** 2026-12-09, in the commit that ships it

**Finished:** 2026-12-09

## Decisions

- [x] **D1.** Should a bare figure ("£50k - £65k base salary") be
  embedded with the benefits, or stay a fact in the details alone, as
  2026-0087's D1 had it? The benefits, settled by the maintainer on
  2026-12-09: remuneration is what the job offers, and search should
  find it by meaning, as a reader of an ad of the samples looks for it there.
  Its figures stay facts in the details, to filter on.

## The plan

**Serves:** structure.

**What:** every line of pay goes into the sieve's embedded benefits
chunk, bare figures too, its figures still facts in the details'
metadata. The normalised description's benefits still open with the
pay, each line once.

**Steps:** a failing test that a bare figure is the benefits, its pay
fact still the details'; the rule; the normalised description; measured
as 2026-0087 was: the lines moved, the embedded share and the test
lines.

**Done when** the test passes; the ad's "£50k - £65k base salary"
is in its benefits chunk and its pay in the details' facts; the test
lines hold at 80%.

## What happened

- **Outcome:** against Done when, met. The rule keeps 2026-0087's rule
  for pay described as a perk, and adds one after it, "pay alone, a
  benefit", so the two can still be weighed apart by a line's `by`.
- **Lines moved** (`cmd/lines -sieve -classify=false`, before and
  after, compared by ad and text): 8,738, all to the benefits: 8,737
  from the details and one from the requirements, a line of terms
  that also says "No Sponsorship or Visa Switch Available", as the pay
  rule comes before the right to work's. Of 30 drawn at random, all
  were pay.
- **Kept back:** a line of terms naming the job's reference ("£28,000 -
  £30,000 | Job Ref: 1234") stays the recruiter's boilerplate, its facts
  kept, as before: a reference isn't worth embedding.
- **The embedded share** (`chunk -json` over all 29,597 ads, with the
  classifier): 81.6% to 82.0%; 197,915 chunks, against 196,003; ads
  with a benefits chunk, 20,435, against 18,543. The details list the
  same 71,905 facts.
- **The normalised description:** its benefits gain 753 lines and lose
  none. The gains are the headings over pay ("Basic Salary:", "Pay
  Rates:"), which now go with their lines into the benefits chunk. No
  line is doubled by the change: six ads newly repeat a line, each one
  the ad itself writes twice.
- **The test lines:** six of the 214 move, all from the details to the
  benefits. The header lines' score goes from 62% to 66%, and the whole
  holds at 80%. The maintainer's judgements of 2026-12-04 predate D1,
  so a title line with pay ("Administrator | Crawley | £30,000 -
  £32,000"), judged the details, now counts as wrong.
- **What's left:** 144 lines of pay that serve as a heading ("In excess
  of £75,000 with uncapped commission") still take the details' kind
  from the lines under them. About 14 moved lines aren't pay at all, but
  a project's or contract's value ("Project Value: £200,000"), which
  the facts step reads as pay: a misread that was already in the
  details' facts, now embedded too.
- **Found after, reading an ad of the samples:** its salary is a field
  ("Salary: £55,000 - £65,000 + Bonus & Benefits"), which the sieve
  copied into the details without reading its facts, since it became
  the default in v0.10.0. Fixed (`chunk.FieldFacts`): 25,936 facts come
  back over every ad, 97,841 against 71,905; ads with pay, 18,940
  against 13,599; 656 salary fields still have none, all without a
  figure ("Competitive, dependent on experience"). No chunk's text
  changed.
- **Fields of pay embedded too,** the maintainer's decision on
  2026-12-09, once the fix showed them: a field whose facts hold pay
  ("Salary: £28,000") goes into the benefits as its line, and stays a
  field of the details, its pay a fact. Over every ad: 8,656 fields, the
  benefits in 23,089 ads against 20,435, and 82.5% embedded against
  82.0%; nothing else moved, and no fact. About 150 of them, read by
  label, aren't pay but the pay grammar's misreads, as the chunker's
  facts always had them: "Hours: 40 Per week", whose "40 Per week" is
  read as pay, and a postcode's "0PA" read as per annum.
