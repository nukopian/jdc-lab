# To do

## Commit roadmap 2026-0081's review to the private data store

**From:** jdc-lab's session, 2026-12-08 (jdc-lab work uncommitted, committed with this task)
**Waiting on:** the maintainer, to see the files first

**What:** the store's `judgements/` holds three new files, uncommitted, as the store's contents are shown to the maintainer before they're committed: `2026-0081-headings-lines.jsonl` (the 283 proposals), `2026-0081-headings.html` (the review page) and `2026-0081-headings.jsonl` (his 180 answers, copied from Downloads). Once he's seen them, commit and push them there, unsigned, with the standard `Co-Authored-By` trailer, as the store's other commits are.

**Check:** `git -C data status --short` is clean, and the store's log has the commit.

## Prune the roadmap's Ideas

**From:** jdc-lab's session, 2026-12-08 (jdc-lab work uncommitted, committed with this task)
**Waiting on:** the maintainer, who found the roadmap "a bit chaotic"

**What:** Ideas has 19 items, some from October, related ones apart. The maintainer keeps, promotes (to Later or Next, its id kept, a Serves line added) or drops (deleted, its id named in the commit) each. Suggestions, his to overrule:

- 2026-0086, a smaller model: **promote to Next** (deployment). 2026-0081 cut the runtime by only 4%, so it's now the lever for the classifier's 5 minutes a run.
- 2026-0084, an employer's setting told by what it does: **promote to Later** (structure), beside 2026-0085, the same weak spot (the employer's text the sieve or the classifier misreads); or merge the two.
- 2026-0075, lone lines that are headings no rule knows: **keep**, or merge into a second round of 2026-0081's learning, which finds such headings by the classifier's labels.
- 2026-0077, the chunker back to its December speed: **drop**, or narrow to the stages before placement the sieve shares. The chunker isn't the default any more.
- 2026-0023, a list with no heading split by its wording: **keep**, but check it against 2026-0080 (role and requirements split by their shape), which may cover it.
- 2026-0082, "contract" read as a work pattern only where it's one: **promote to Later** (metadata): the sieve's guards work around the grammar, and the chunker still lists 3,268 lines as contract jobs.
- 2026-0037, 2026-0038, 2026-0039, embeddings run from Go: **keep**; 2026-0036's tokenizer, shipped, is their first half.
- 2026-0009, 2026-0030, 2026-0031, 2026-0032, 2026-0035, 2026-0049, larger questions (fair model test, taxonomies, judged queries, a managed service): **keep**; they wait on data or access.
- 2026-0025, 2026-0027, 2026-0065, 2026-0068, 2026-0074, 2026-0076, 2026-0078, smaller fixes: **keep**, each a line or two.

Also, done in the same session: the items' metadata lines written one way ("**Added:** …; to Later …. **Size:** …", then **Depends on:** on a line of its own), and Later in most-useful-first order.

**Check:** each idea decided, in one `docs:` commit naming the ids dropped.
