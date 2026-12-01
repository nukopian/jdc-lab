# 2026-0066. Base pay told from on-target earnings

**Status:** open

**Decisions:** D1 open: the values. D2 open: what says which. D3 open: a
plain figure beside an on-target one. D4 open: overtime. D5 open: a
minimum. D6 open: uncapped. D7 open: what isn't pay. D8 open: how it's
checked.

**Origin:** roadmap 2026-0066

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

- [ ] **D1.** Which values? Recommended: `basis`, on a pay fact: `base`
  or `on target`, and none where an ad doesn't say. A commission isn't a
  third: "commission-based" pay is the on-target figure's, and its part
  is rarely stated alone.
- [ ] **D2.** What says which? Recommended: the words that go with the
  figure, just before it ("OTE of", "basic salary:") or just after ("OTE",
  "basic"), up to the next figure, so that in "£15 - £17 OTE £40,000" the
  OTE is £40,000's; not "commission" or "bonus" alone, as "£40,000 +
  commission" makes the figure the base. A total that names its parts
  ("£50,000, including basic salary, overtime and commission") is on
  target.
- [ ] **D3.** A plain figure in an ad that gives an on-target one ("£39,700
  pa (OTE £50k)")? Recommended: base, where it's in the same line and
  nothing else says what it is, and left with no basis elsewhere in the
  ad, as it may be a bonus or another job's.
- [ ] **D4.** Earnings with overtime ("OTE up to £60,000 with overtime")?
  Recommended: on target, with no value of its own: it's what can be
  earned, not what's paid, which is what a search would want to tell.
- [ ] **D5.** Is a lone on-target figure a minimum? Recommended: no, a
  maximum ("OTE £60,000" is `max: 60000`), unless the ad says it's a
  floor ("OTE £60,000+", "in excess of"), which keeps the minimum.
- [ ] **D6.** "Uncapped"? Recommended: `uncapped: yes` on the on-target
  fact of a line that says it, and nothing where there's no such figure.
- [ ] **D7.** Sums that aren't pay, bonuses, allowances, rewards and
  projects, a tenth of the facts? Recommended: left to roadmap 2026-0063,
  which has the referral rewards and turnovers already, and which would
  gain the rest; only not given a basis here.
- [ ] **D8.** How is it checked? Recommended, as roadmap 2026-0047's
  was, tuned on half the ads, by a hash of their IDs: 40 facts read as on
  target, drawn by ad from the other half, at least 36 right, figures
  included; 40 read as base, at least 36; 20 ads that name on-target
  earnings beside a figure and have none read, at least 15 rightly; and
  the 20 commonest lines read from, none wrong.

## The plan

Written when work starts.

## What happened

Nothing yet.
