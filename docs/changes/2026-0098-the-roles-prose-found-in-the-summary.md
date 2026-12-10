# 2026-0098. The role's prose found in the summary

**Status:** shipped, unreleased

**Decisions:** D1 settled: a cue first, the classifier after. D2 settled: the run of task paragraphs back from the summary's end, never the first. D3 settled: the role's prose only; stranded tasks and requirements are idea 2026-0099. D4 settled: only where the role is a list alone. D5 settled: a paragraph half client, half task stays. D6 settled: judged right about 9 in 10 on a blind sample, those left spot-checked.

**Origin:** roadmap 2026-0098, the maintainer on 2026-12-10, after a

**Started:** 2026-12-10, in e6dfdb7

**Finished:** 2026-12-10
role of a list alone gained "Responsibilities"

## Decisions

- [x] **D1.** How is a summary paragraph about the task told from one
  about the client? A cue first, for the clear cases: the role or the
  person as the subject, doing the work ("In this varied role you will
  act as…", "The role will be mainly…", "The successful candidate will
  be responsible for…"), not joining or working for someone ("You'll
  be working for an innovative…", "join our…"). Then the classifier,
  asked role or summary, for what the cue leaves, measured on its own.
  Settled by the maintainer on 2026-12-10: rules first, as the lab
  prefers, a model only where they fall short.
- [x] **D2.** Which paragraphs may move? (Revised the same day: see What happened.) From the summary's end,
  working back, the unbroken run of paragraphs about the task, past a
  call to apply already left out, stopping at the first that isn't
  one, and never the summary's first, which says what the job is.
  They move to the head of the role, before "Responsibilities", in
  their order. Settled by the maintainer on 2026-12-10: the summary's
  penultimate paragraphs, those focused on the task, not the client.
- [x] **D3.** The summary strands other kinds too: list items that are
  tasks ("- Keeping the vehicle clean, tidy and presentable"),
  requirements ("The successful Bodyshop Manager will have a proven
  track record…"), who'd suit ("Are you a qualified and passionate
  Nursery Nurse…?"). In scope? No: this item moves the role's prose
  only; the rest is idea 2026-0099, to be counted first. Settled by
  the maintainer on 2026-12-10.
- [x] **D4.** Only where the role is a list alone, or also where an ad
  has no role? Only where the role is a list alone: its tasks are
  there and its prose likely in the summary. An ad with no role is
  another case. Settled by the maintainer on 2026-12-10.
- [x] **D5.** A paragraph half about the client, half about the task
  ("You'll be joining a growing firm, where you'll manage a team of
  five")? It stays in the summary, as KINDS.md never splits a line,
  and a wrong move costs more than none; the judged sample shows
  whether that's too cautious. Settled by the maintainer on
  2026-12-10.
- [x] **D6.** Done when? A blind sample of about 100 moved paragraphs
  judged right about 9 in 10, a model judging first and the maintainer
  settling, and a spot-check of those left behind, to see what the cue
  misses. Settled by the maintainer on 2026-12-10.

## What's known

On 2026-12-10, over every ad: 6,955 ads have a role that is a list
alone, under "Responsibilities"; 1,781 of them have a later summary
paragraph opening "You'll", "You will", "In this role" or "As a".
Of the later paragraphs of those ads' summaries, 5,443 are the last
but one and 3,779 the one before; besides the role's prose they hold
the client's pitch, who'd suit, requirements, stranded list items and
headings ("Working hours per week:").

## What happened

Done with 2026-0100, in one pass once every line is placed
(`internal/sieve/moves.go`), as both move lines between the summary and
the role; it writes nothing of its own, no heading nor a line the ad
didn't have.

- **The cue** (D1): a paragraph opening with the role or the person
  doing the work, from a list of verbs ("You will supervise…", "In this
  role you will…", "The role will involve…", "The successful candidate
  will be responsible for…", "As a [title], you'll lead…"), not one
  about the client ("You'll be working for…", "working with a leading
  contractor"), the candidate ("You will have…", "The role will suit…")
  or the job's terms ("21 hours per week", "based from their office").
  The classifier wasn't asked again: a summary line no rule placed
  carries its verdict already.
- **Measured** over every ad, without the classifier: 542 paragraphs in
  511 ads go to the head of the role, before "Responsibilities".
- **Judged blind** (D6): 44 of 100 moved lines drawn across this item
  and 2026-0100, the judge agent first: 37 right, 3 wrong, 4 unsure; the
  3 wrong and 2 of the unsure (the job's terms, who'd suit) are now left
  in the summary. A wider cue, "you'll" before any verb, was tried and
  reverted: 27 of 40 of what it added right, catching the client ("You
  will be working with a leading contractor…") and framing lines. The
  maintainer read 6 ads' before and afters: 5 right, and 1 showing two
  more rules, made at their word: a summary line labelled "Benefits:"
  or "Package:" goes to the benefits (83 lines in 81 ads), and a role
  line ending with a colon ("The role of the Project Manager will
  involve:") heads its list in place of "Responsibilities" (532 roles).
- **Left behind** (D6's spot-check): of the later summary paragraphs
  opening "You'll", "You will", "In this role" or "As a" in ads whose
  role is still a list alone, 1,819 at first, 83 are requirements, rightly
  left; about 1,100 sit before a later paragraph that isn't about the
  task, where D2's walk back from the end stops; the rest the cue missed.
- **"Responsibilities"** goes over a role whose opening went to make the
  summary, leaving only its responsibilities' part; 3 ads lose it, their
  role's list mixing items of two sections.
- **With the classifier,** as the lab runs: embedded 81.3%, as before,
  in 202,846 chunks, 680 more, all summaries; ads with no summary 3,522
  to 2,852.
- **D2, revised** by the maintainer the same day, shown 1,100 task
  paragraphs left behind: the walk back from the summary's end steps
  past the paragraphs that close it, the job's terms ("This vacancy is
  for a full-time position, based at our Northampton office."), who'd
  suit, the client's or the opportunity's pitch, which stay at the
  summary's end; and a line introducing the role's list ("As the
  Construction Manager your responsibilities will include but are not
  limited to:") moves with the task's paragraphs and heads the list.
  160 more paragraphs in 145 ads; the maintainer read 10 ads' before and
  afters, all right. A summary's stranded list of duties is still left,
  2026-0099's.
- **Outcome:** against Done when: 88 of the 100 judged right outright,
  the misses since fixed, and the maintainer's reading right but for
  the one now fixed; no text written or lost but the subheading.
