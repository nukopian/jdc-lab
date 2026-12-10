# 2026-0085. An employer's inclusion statement, boilerplate

**Status:** shipped, unreleased

**Decisions:** D1 settled: the employer's own statement in prose. D2 settled: a welcome naming experience is desirable, one naming groups boilerplate. D3 settled: the maintainer's before and afters.

**Origin:** roadmap 2026-0085, from a reading of the 2026-12-01 sample's run on 2026-12-08

**Started:** 2026-12-10

**Finished:** 2026-12-10

## Decisions

- [x] **D1.** Which inclusion lines become boilerplate? Only the
  employer speaking of its own equal opportunity, diversity or
  inclusion, in prose ("We are committed to equality of opportunity…",
  "we run an inclusive recruitment process", "we welcome people from
  different backgrounds"). List items stay where they are: a
  candidate's "Commitment to equality, diversity and inclusion" is a
  requirement, "An inclusive culture where you can be yourself" a perk.
  A school's or a care setting's inclusiveness ("committed to inclusive
  education") stays, as it describes the setting. Settled by the
  maintainer on 2026-12-10.
- [x] **D2.** A welcome that names people? One naming experience or a
  background of work ("candidates with experience in reception,
  administration…") says who'd suit the job, so it's desirable. One
  naming protected groups ("particularly welcome applications from
  Black, Asian and Minority Ethnic…") is the employer's policy, not who'd
  suit, so it's boilerplate. Settled the same day.
- [x] **D3.** Done when? The maintainer marks before and afters of
  about a dozen ads, with the counts over every ad; no model-judged
  sample, as the maintainer settles these faster and better. Settled the
  same day.

## The plan

**Serves:** structure

**What:** an employer's inclusion statement in other words than "equal
opportunities" goes to the boilerplate, where the classifier had called
it the summary; a welcome of experience goes to the requirements, as
desirable.

**Done when** the maintainer marks a dozen ads' before and afters
right, fixing what they mark wrong, and nothing else moves.

## What happened

- A new cue, `inclusion`, lists an employer's ways of saying it
  ("equality of opportunity", "diversity and inclusion", "from
  different backgrounds", "we celebrate diversity", "want everyone to
  feel welcome", "committed to fostering an inclusive"…). A line is
  boilerplate only when it's prose, holds the cue, and the employer
  speaks of itself (the cue for that, or "is committed to", "are
  central to"), and it doesn't seek someone, welcome experience, or
  describe a setting (pupils, learners, residents, patients…). The
  policy cue gained "welcome applications from people of all" and
  "under-represented in our".
- A welcome of experience ("We welcome applications from teachers with
  experience across English Language…") is who'd suit, so desirable.
- Three tries, each checked over every ad:
  - A comma in the cue's list split "feel welcome, valued" into two
    phrases, and "valued" alone caught 1,123 lines ("projects valued at
    £4m"). The cue's phrases take no commas.
  - The candidate's own commitment in prose ("Commitment to and
    knowledge of advancing equality, diversity and inclusion") was
    caught, so the employer must speak of itself.
  - A school's "inclusive learning environment" and "Previous
    experience is beneficial…" were caught, so settings and welcomes of
    experience are left alone.
- **Over every ad:** 97 lines to the boilerplate, 5 to the requirements
  as desirable, and 5 to uncategorised. The embedded share went from
  81.3% to 81.2%, in 202,853 chunks.
- **The maintainer's before and afters:** 10 of 11 right. The one
  wrong was a welcome ending in a colon ("We welcome applications from
  candidates with experience in roles such as:"), which moved alone and
  left its list behind. A one-sentence welcome ending in a colon now
  stays with its list; that put the one line back, and moved nothing
  else.
- The roadmap's example, an ad of the samples, was already boilerplate before
  this change, its "Be Yourself:" section left out by another rule.
- Not done: the same ad's perk the classifier calls the role (a
  running club), the employer's culture as a perk. That's no
  inclusion statement, so it stays outside this item.
