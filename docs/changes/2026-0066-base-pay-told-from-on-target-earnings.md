# 2026-0066. Base pay told from on-target earnings

**Status:** in progress

**Decisions:** D1 settled: base, on target, or none. D2 settled: the words
beside the figure. D3 settled: base in the same line only. D4 settled: on
target. D5 settled: a maximum, unless a floor. D6 settled: on the line's
on-target fact. D7 settled: 2026-0063's. D8 settled: samples judged.

**Origin:** roadmap 2026-0066

**Started:** 2026-12-01, in f7ec684af460668b8992ad2f08f77054b89649ab

## Measured before the decisions

On 2026-12-01, over the four samples' 27,094 distinct ads, by the words
beside each figure, so roughly. 17,655 ads have a pay fact, 31,947 of
them in all, as `facts.Find` reads the lines of sections that aren't the
employer's:

| Words beside the figure | Facts | Ads | Such as |
|---|---:|---:|---|
| on-target or potential earnings | 1,527 | 1,035 | "OTE £60,000", "£50,000 - £65,000 OTE", "potential to earn up to £64,000" |
| base or basic | 1,977 | 1,487 | "£35k basic", "Base salary: £46,000" |
| another sum | 3,315 | 2,496 | a bonus, an allowance, a referral reward, overtime's rate, "£140mil project" |
| none of these | 25,128 | 16,065 | "£28,000 - £30,000 per annum" |

Of the 1,035 ads with an on-target figure, 548 give a base by name, 275
more only a plain figure beside it, and 212 neither.

A lone figure is read as the minimum: 830 on-target facts, in 602 ads,
have a minimum and no maximum ("OTE £60,000"), and only 301 a maximum
alone, for "up to". 214, in 158 ads, are in a line that names overtime
("OTE up to £46,000" after "weekend overtime potential"). 384 ads say
"uncapped" in a line with pay.

## Decisions

- [x] **D1.** Which values? Settled on 2026-12-01: `basis`, on a pay fact: `base`
  or `on target`, and none where an ad doesn't say. A commission isn't a
  third: "commission-based" pay is the on-target figure's, and its part
  is rarely stated alone.
- [x] **D2.** What says which? Settled on 2026-12-01: the words that go with the
  figure, just before it ("OTE of", "basic salary:") or just after ("OTE",
  "basic"), up to the next figure, so that in "£15 - £17 OTE £40,000" the
  OTE is £40,000's; not "commission" or "bonus" alone, as "£40,000 +
  commission" makes the figure the base. A total that names its parts
  ("£50,000, including basic salary, overtime and commission") is on
  target.
- [x] **D3.** A plain figure in an ad that gives an on-target one ("£39,700
  pa (OTE £50k)")? Settled on 2026-12-01: base, where it's in the same line and
  nothing else says what it is, and left with no basis elsewhere in the
  ad, as it may be a bonus or another job's.
- [x] **D4.** Earnings with overtime ("OTE up to £60,000 with overtime")?
  Settled on 2026-12-01: on target, with no value of its own: it's what can be
  earned, not what's paid, which is what a search would want to tell.
- [x] **D5.** Is a lone on-target figure a minimum? Settled on 2026-12-01: no, a
  maximum ("OTE £60,000" is `max: 60000`), unless the ad says it's a
  floor ("OTE £60,000+", "in excess of"), which keeps the minimum.
- [x] **D6.** "Uncapped"? Settled on 2026-12-01: `uncapped: yes` on the on-target
  fact of a line that says it, and nothing where there's no such figure.
- [x] **D7.** Sums that aren't pay, bonuses, allowances, rewards and
  projects, a tenth of the facts? Settled on 2026-12-01: left to roadmap 2026-0063,
  which has the referral rewards and turnovers already, and which would
  gain the rest; only not given a basis here.
- [x] **D8.** How is it checked? Settled on 2026-12-01, as roadmap 2026-0047's
  was, tuned on half the ads, by a hash of their IDs: 40 facts read as on
  target, drawn by ad from the other half, at least 36 right, figures
  included; 40 read as base, at least 36; 20 ads that name on-target
  earnings beside a figure and have none read, at least 15 rightly; and
  the 20 commonest lines read from, none wrong.

## The plan

**Serves:** metadata

**What:** say of a pay fact whether it's the base or what can be earned
on target, "£35,000 basic" or "OTE £60,000", and stop reading a lone
on-target figure as the least a job pays.

**Why:** pay is what search would filter on, and the details treat every
figure alike: about 1,035 of 27,094 ads give an on-target figure, in 602
of them read as a minimum, so a job paying £35,000 would be found for
£60,000.

**What's known:** the measurements above. `facts.Find` gives each fact's
place in its line, so the words beside it can be read there; what makes a
line a line of facts mustn't change, so no chunk's text does. The details
list each fact once, by its kind and values, so a figure with a basis and
the same without are two facts.

**Steps:**

1. Save every ad chunked before.
2. Failing tests first, in made-up text, for each of D1 to D6; then the
   reading in `internal/facts`, of a line and the pay facts found in it.
3. In the chunker, a figure with no basis gives way to the same figure
   with one.
4. Chunk every ad again: the facts read each way, before and after; that
   no chunk's text changes; and the time.
5. D8's samples, drawn before any is looked at, judged, and kept in the
   private data store.
6. PIPELINE.md's Facts, the README, and the CHANGELOG.

**Done when** its pay facts say which they are, with tests in made-up
text; D8's checks pass; no chunk's text changes; and PIPELINE.md's Facts
says how.

## What happened

Nothing yet.
