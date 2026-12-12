# 2026-0119. The ad's own facts back in the sieve

**Status:** shipped in v0.14.0

**Decisions:** None open: the chunker's rules, brought back as they were.

**Origin:** roadmap 2026-0119, from 2026-0118's judging

**Depends on:** 2026-0118

**Started:** 2026-12-12, in 643cf02

**Finished:** 2026-12-12

## The plan

**Serves:** metadata

**What:** the facts the chunker read from the whole ad, which the sieve
never took over, back in the sieve's details: where the job is worked,
remote or hybrid, weighed across the ad (roadmap 2026-0047), in place
of what the pattern grammar reads line by line; the checks the job
requires (2026-0062); on-target pay with no currency sign; and pay that
another fact says more of given way to it (2026-0066).

**Why:** since the sieve became the default, on 2026-12-08, its
details have lacked all four. 2026-0118 found remote right only 3 times
in 17 ("remote location of the home", "not suitable for remote", "3
days office / 2 days WFH"); over every ad its details list no check at
all, though the README says the lab reads them. The chunker's code was
retired with it (2026-0111), and is in git at 1d7ee00.

**Steps:**

1. Bring the chunker's `arrangements`, `checks`, `bareTargets`,
   `givenWay` and the listing once by values back into `internal/chunk`
   as one exported function, `AdFacts`, with their tests from 1d7ee00.
2. The sieve's details list the line facts without remote and hybrid,
   then `AdFacts`; a details chunk is made for them if the ad has none.
3. The 2026-0118 review's misreadings as tests: each of its six remote
   cases.
4. Measured over every ad: the details' facts by kind and value before
   and after, and every chunk's text unchanged, as only the lists of
   facts should move; `retrieval-set`'s listings' remote and hybrid
   counts. The facts test isn't rerun here.
5. PIPELINE.md's facts and What it measured, the README and the
   CHANGELOG.

**Done when** the sieve's details list remote and hybrid as the
chunker's rule reads them, the checks and bare on-target pay, every
chunk's text unchanged, the review's six remote cases right.

## What happened

- **Outcome:** as Done when. Over every ad of the four samples, 29,240,
  every chunk's text and kind and every ad's embedded share are
  unchanged; only the details' facts moved:

  | Fact | Listed before | After | Ads before | After |
  |---|---:|---:|---:|---:|
  | check | 0 | 9,921 | 0 | 6,766 |
  | remote | 952 | 190 | 817 | 190 |
  | hybrid | 2,714 | 3,211 | 2,335 | 3,211 |
  | pay | 24,707 | 25,139 | 18,241 | 18,234 |
  | pay, on target | 2,012 | 2,089 | 1,814 | 1,885 |
  | all | 81,484 | 91,649 | | |

  Every other kind is as it was. The listings of the facts-as-filters
  test: remote 180, hybrid 3,040, as on the chunker's facts exactly. The six remote misreadings of 2026-0118's review are tests,
  read rightly, and so are the chunker's tests of the four rules,
  through the sieve.
- **Changes from the plan:**
  - "x2 days in office, 3 WFH" comes out hybrid with visits, not
    hybrid, as "x2 days" isn't read as days; not remote, which is what
    mattered, so the rule stands as it was, and the test says why.
  - The facts figure of 2026-12-11, 82,491, was counted otherwise than
    could be repeated here; the change is given as counted before and
    after on the same run, 81,484 to 91,649.
  - The facts test isn't rerun, as planned.
  - **After it shipped,** the wash-up before v0.14.0 found the details
    listing a fact twice where it's written two ways, as the sieve
    lists facts once by their text, not by their values as the chunker
    did; `chunk.Listed` now lists them once, 5,958 fewer: 81,484 facts
    before this item, 85,691 after, every ad keeping each kind it had.
  - **A fifth loss, found by comparing with the chunker.** Asked whether
    anything else had been lost, the chunker as it stood at 1d7ee00 was
    run over every ad, and what it lists set beside the sieve's, kind by
    kind. Remote, hybrid and the checks then agreed; but in 798 ads the
    chunker listed a base salary the sieve didn't. An ad stating its pay
    twice, plain ("£48,000-£50,000 + 10% Bonus") and as a basic salary,
    had the sieve list it once by its text, the first, plain; the
    chunker kept the base. The sieve now lists a fact once by its text
    and values, so `chunk.Listed` keeps the fuller (2026-0066): 798 ads
    to 7, and on-target pay 91 to 23. The rest of what only the chunker
    lists, sampled, is mostly the chunker wrong (an allowance, referral
    vouchers or holiday pay as pay; "contract negotiation";
    "permanent" in an agency's account of itself), with a tail where
    the sieve's rules of 2026-0101 and 2026-0110 over-reach ("This is a
    permanent role" in a recruiter's notice): their trade-offs, not a
    reading lost.
