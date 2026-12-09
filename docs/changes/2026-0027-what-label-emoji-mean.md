# 2026-0027. Keep what label emoji mean, wherever they are

**Status:** in progress

**Decisions:** D1 settled: a line with " | " and a label emoji is a strapline, its emoji gone. D2 settled: every clock face is Hours. D3 settled: 📞 is no label.

**Origin:** roadmap 2026-0027

**Started:** 2026-12-09, in the commit that ships it

## Decisions

- [x] **D1.** What happens to a label emoji in mid-line ("📍 Scunthorpe |
  💰 Up to £24 per hour + Bonus | 🕐 Monday to Friday | 📋 Permanent",
  46 uses in 38 ads)? Settled by the maintainer on 2026-12-09: any line
  with " | " and a label emoji is a strapline, wherever it is in the ad.
  Its emoji go and no label is written, even at its start, and it's
  split as a strapline is (2026-0089), its pieces placed by the facts,
  places and pay, with no title or pay needed.
- [x] **D2.** Should all 24 clock faces (🕐 to 🕧) be Hours, as 🕒 is?
  Yes, settled by the maintainer on 2026-12-09: 55 lines open with
  another, with the same check that the text reads as hours.
- [x] **D3.** How is decoration told from a label ("📞 Participate in an
  on-call rota" read as a contact)? Settled by the maintainer on
  2026-12-09: 📞 is no label; the emoji goes and the sieve places the
  text, as that line is boilerplate.

## The plan

**Serves:** structure.

**What:** in cleaning, every clock face is Hours, 📞 no label, and a line
with " | " and a label symbol takes no label and is reported as a
strapline (`clean.Strapline`). The blocks stage carries that as a cue,
which spares the line the bar split and the headings stage reads as
text, and the sieve splits such a line into pieces wherever it is.

**Steps:** failing tests in cleaning (the clock faces, 📞, a strapline's
line) and in the sieve (a strapline of symbols under a heading); the
change; then over every ad, the share embedded, the facts and the test
lines.

**Done when** the tests pass and the change is measured over every ad.

## What happened
