# 2026-0099. Lines of other kinds stranded in the summary

**Status:** shipped, unreleased

**Decisions:** none open: the maintainer asked for it to be done, and its spot checks settled the details.

**Origin:** roadmap 2026-0099, split from 2026-0098's D3

**Started:** 2026-12-10

**Finished:** 2026-12-10

## The plan

**Serves:** structure

**What:** the summary holds lines of other kinds where an ad puts them
before any heading: what's required, a benefits list, the duties. Each
moves to its chunk where a rule can tell it, a line ending in a colon
with its list.

**Done when** the lines moved are marked right in the maintainer's
before and afters, and nothing else moves.

## What happened

- **What's required** ("The successful Bodyshop Manager will have…",
  "You should hold a valid HGV licence") goes to the requirements, before
  their list, so "Essential" and "Desirable" stand; it shipped first, in
  the change of 1393717.
- **A line introducing a list, with its list,** goes to the chunk the
  line names: an offer ("In return…, we're offering…:"), then what's
  required ("To be considered…, you will have:", "Experience required
  for…:"), then a benefits word, then the duties ("Key
  responsibilities…:", "…activities such as:"). One that names none
  ("The school places a strong emphasis on:") stays with its list. Over
  every ad: 669 lines in 150 ads to the role, 434 in 135 to the benefits,
  235 in 56 to the requirements.
- **Not done:** bare list items and lines that say nothing of their kind
  ("- Based in Enfield", "- Partition walls"). Telling them apart is a
  judgement of meaning, left for the classifier's second opinion in
  2026-0097, not more rules.
- **Tried and narrowed:** a line ending "…experience:" counted as what's
  required wherever the word was, so "…pupils who may experience:" and
  "…(dependent on experience) with these great benefits:" moved; the word
  must now open the line, and a plain offer is asked first.
- **With it,** from the maintainer's spot checks the same night: an empty
  summary takes the role's first line of prose (2026-0100); a short line
  of pay is the benefits whatever its heading; a line only naming the
  role ("The HGV Technician Role") is left out; a lone pay line a listed
  item repeats is left out; "What you'll need to succeed:" opening the
  requirements is their "Essential"; a bare label over more of them
  ("Personal Attributes") is left out; a list item ending in a colon over
  a lettered list is prose, the lettered lines a list of their own; and
  one blank line sets two lists apart.
- **Over every ad,** against 1393717: embedded 80.8% to 80.7%, in 205,032
  chunks; ads with no summary 2,304 to 1,571; facts 83,519, as before.
  No chunk opens with a blank line or holds two in a row.
