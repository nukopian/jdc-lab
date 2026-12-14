# Diagnostics

Every message the sieve gives has a code, `SIVnnnS`: `SIV`, a
number, and a severity letter. This manual is generated from the
registry in `pkg/sieve/diagnostics.go` by `go test ./pkg/sieve -update`;
don't edit it by hand.

| Letter | Severity |
| --- | --- |
| I | Information: nothing wrong |
| W | Warning: done, with a caveat |
| E | Error: this request or ad failed; the sieve is fine |
| S | Severe: the sieve lost a function, and carries on |
| T | Terminating: the process can't go on |

## SIV400E

**Message:** Invalid request: …

**HTTP status:** 400 Bad Request

The batch can't be read as it stands: no ads, an artefact the sieve doesn't know, or an ad with no id.

**What to do:** Correct the request, as the message says, and send it again.

## SIV422E

**Message:** Ad … could not be placed: …

**HTTP status:** 422 Unprocessable Entity

The sieve failed on this ad; the others in the batch are unaffected.

**What to do:** Report the ad's id; sending it again gives the same answer.

## SIV504E

**Message:** Ad … not reached before the deadline

**HTTP status:** 504 Gateway Timeout

The deadline came before this ad was placed, so the sieve stopped; the ads before it were placed.

**What to do:** Send the ads not reached again, or allow more time.

## SIV601T

**Message:** Artefact … has checksum …, not the manifest's …

**HTTP status:** none

An artefact differs from the one its manifest names, so the version stamp would not say what shaped the answers.

**What to do:** Supply the artefact the manifest names, or the manifest that goes with it.

## SIV602T

**Message:** Artefact … can't be read: …

**HTTP status:** none

An artefact, or the manifest of checksums beside it, is missing, can't be read, or isn't in the manifest.

**What to do:** Supply it at the path given, with its line in the manifest, or build the sieve without it.

## SIV610W

**Message:** No classifier: placing by rules alone

**HTTP status:** none

The sieve was built without a classifier, so lines the rules can't place are left uncategorised.

**What to do:** None, if rules alone are wanted; otherwise pass a classifier in.

## SIV900S

**Message:** Ad …: a panic, recovered: …

**HTTP status:** none

A defect in the sieve: placing this ad panicked. The ad failed, and the sieve carries on.

**What to do:** Report it, with the ad's id: it is always a bug.
