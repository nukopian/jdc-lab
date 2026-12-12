# 2026-0119. The ad's own facts back in the sieve

**Status:** in progress

**Decisions:** None open: the chunker's rules, brought back as they were.

**Origin:** roadmap 2026-0119, from 2026-0118's judging

**Depends on:** 2026-0118

**Started:** 2026-12-12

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
retired with it (2026-0111), and is in git at 8f5b5f5.

**Steps:**

1. Bring the chunker's `arrangements`, `checks`, `bareTargets`,
   `givenWay` and the listing once by values back into `internal/chunk`
   as one exported function, `AdFacts`, with their tests from 8f5b5f5.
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

Nothing yet.
