# 2026-0114. sieved, the service

**Status:** open

**Decisions:** D1 open: a deadline reached inside a classifier call
(recommended: stop between its batches). D2 open: a caller gone, told
from a deadline (recommended: `SIV499I`). D3 open: the ad's totals told
apart from zero (recommended: a `totals` object). D4 open: `"leave
out"` on the wire (recommended: `leave_out`). D5 open: facts both in
the chunks and flat (recommended: keep both).

**Origin:** roadmap 2026-0114, split from 2026-0061, whose
[record](2026-0061-the-service-grown-into-a-proof-of-concept.md) keeps
the decisions behind it (D3, D8, D9); these questions came from
[2026-0113](2026-0113-the-sieve-as-a-library.md)'s wash-up, on
2026-12-14

**Depends on:** 2026-0113

## Decisions

Each needs settling before callers depend on the wire format or the
service's behaviour under load, which is why they wait for `sieved`
rather than being fixed in the library's wash-up.

- [ ] **D1.** What happens when the deadline comes while the classifier
  is running? Today `Rank` checks the deadline only when it starts, then
  runs to its end, so a batch can come back placed after its deadline,
  and the work done past it is spent when the service can least afford
  it. 2026-0061's D8 has the work stop at the deadline. The options:
  1. **Stop between the classifier's batches** of eight pairs, giving
     `internal/classifier` a method that takes the context, and mark
     the request's ads not reached.
  2. **Let it run, and have the handler answer at the deadline,**
     throwing the late result away: the caller is answered in time, but
     the work goes on.
  3. **Let it run, and keep the late result,** as now.

  Recommended: the first. A batch of eight takes a few milliseconds
  (about 16 ms an ad, measured in 0113's wash-up), so it bounds the
  overrun to that, and the work stops when the caller has stopped
  waiting. The second answers on time but keeps the cores busy for no
  one, which under load is what D8's shedding is meant to avoid; the
  third breaks D8.
- [ ] **D2.** Is a caller that has gone told apart from a deadline
  reached? Both are `SIV504E` today, as the library sees only a context
  done. The options: keep one code, or give a cancelled context its
  own. Recommended: its own, `SIV499I`, information, as nothing is wrong
  with the sieve, and no HTTP status, as no one is left to answer (499
  is the status some proxies log for a client that closed its request,
  but it isn't a registered one). Why: a count of `SIV504E` is a
  measure of the sieve being too slow, the signal to scale on; callers
  giving up, as a client's own timeout or a user leaving a page, would
  muddy it.
- [ ] **D3.** How are an ad's token totals told apart from zero? They're
  left out of the JSON when zero, so an ad that embeds nothing reads
  the same as one whose chunks weren't asked for. The options: never
  leave them out, which makes them appear as zero when not asked for,
  the same muddle the other way; or put them in an object of their
  own, `"totals": {"tokens": …, "embedded_tokens": …,
  "unmapped_tokens": …}`, there when the chunks are asked for, and its
  fields always written. Recommended: the object. Absent then means
  not asked for, and zero means zero, which is what a caller's code
  can rely on without reading the request again.
- [ ] **D4.** Is a chunk's use `"leave out"` on the wire? It's the only
  value with a space: a status is `not_reached`, an artefact `chunks`.
  Recommended: `leave_out`, mapped at the library's edge, so the lab's
  runs and pages, which say "leave out", don't move. Why: a value with
  a space is awkward wherever a client turns the values into names,
  such as enums in generated code, and the wire format is the one place
  a change costs nothing now and something later.
- [ ] **D5.** Are facts given both in the details chunk and flat? A
  caller asking for `chunks` and `facts` gets them twice. The options:
  keep both; drop them from the chunks; or drop the flat list.
  Recommended: keep both. A caller filtering by pay or hours asks for
  `facts` alone, without the chunks; a chunk carries its facts so that
  it explains itself, as chunkd's pages need; and a caller gets both
  only by asking for both. Neither alone serves both callers.
