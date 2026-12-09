# 2026-0029. Keywords and titles read as fields

**Status:** open

**Decisions:** D1 settled: a closing string of six or more bar-separated items is a `keywords` field, metadata, not embedded.

**Origin:** roadmap 2026-0029; D1 from the maintainer's reading of ad 225682659 on 2026-12-09

## Decisions

- [x] **D1.** How is a string of keywords at an ad's end placed?
  "Installation | Project Engineer | LEV | Dust| Extraction | Duct| Fume
  | Mechanical | Electrical | M&E | Project Management | Greater
  Manchester | Wigan | Warrington", the last line of ad 225682659, sat
  in the requirements. Settled with the maintainer on 2026-12-09: a line
  of six or more short items between bars, in the ad's last few lines,
  is a `keywords` field in the details, metadata, left out of the
  embeddings, whether or not it's in bold. Not boilerplate: about this
  job, not the recruiter's, a median 61% of its items found elsewhere
  in the ad, and some only there ("ISO | NIST | DORA | IEC62443"), so
  kept for filters, keyword search and linking to the taxonomies.
  Position decides, not shape alone: of such lines, 101 are in an ad's
  first three lines, mostly straplines of the job's terms and title,
  which the sieve's header step reads, 25 in the middle, and 20 in its
  last three.
