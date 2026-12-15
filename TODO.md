# TODO

## Headings lost when an ad is pasted as plain text

**From:** jdc-lab's session, 2026-12-15 (jdc-lab 1e476b147f6558cb8b0f5510460e1143bf6de41f)
**Waiting on:** nothing

**What:** pasted as plain text into `sieved -try`'s page, an ad loses
headings that only its markup made headings. Found by hand: in the ad
in `data/runs/latest/ads.jsonl` whose HTML opens "Software Developer -
Python (Contract)", the four lines after "Skills & Experience" go to
role, and only its last two to requirements. Its HTML is placed right,
under "Essential", by chunkd and `sieved` alike.

**Why:** callers may send text, not HTML; the try page turns each line
of pasted text into a paragraph, with no bold, so a heading known only
by its bold is a plain line.

**What's known:** reproduced through a local `sieved` (strip the tags,
keep line breaks and list items as lines, wrap each line in `<p>` as
the try page's `asHTML` does). "Responsibilities" is still taken as a
heading in the text version; "Skills & Experience", a line between two
lists, isn't.

**Steps:**

1. Open a record (2026-0121, the next id) with the plan.
2. Count over every ad of the latest run, the HTML stripped as above
   against the HTML itself, how many lines change chunk, and which
   headings were lost; save the before and after runs.
3. Decide with Iain whether the rules should take such a line as a
   heading (a short line, with no full stop, between lists or before
   one, whose words are a known heading's), or the try page and callers
   should send HTML; if rules, a failing test first, and a pipeline
   compare showing what else moved.

**Done when:** the count is in the record, the decision is made, and,
if it's a fix, this ad's text version places "Skills & Experience"'s
lines in requirements.
