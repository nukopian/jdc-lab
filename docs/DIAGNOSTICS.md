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

**Message:** Ad … has no text to place

**HTTP status:** 422 Unprocessable Entity

The ad has neither a title nor a word in its description, so there is nothing to place. The others in the batch are unaffected.

**What to do:** Send the ad with its title and description; sent as it is, it gives the same answer.

## SIV499I

**Message:** Ad … not reached: the caller has gone

**HTTP status:** none

The caller stopped waiting, by hanging up or by cancelling, before this ad was placed, so the sieve stopped. Nothing is wrong with the sieve, and no one is left to answer, so it has no HTTP status. It is told apart from SIV504E so that a count of that code measures the sieve being too slow.

**What to do:** None: the caller chose to stop. Send the ads again if they are still wanted.

## SIV500E

**Message:** Ad … could not be placed: …

**HTTP status:** 500 Internal Server Error

The sieve, or something it runs, such as its classifier, failed while placing the batch, so none of its ads were placed. It is not the caller's fault.

**What to do:** Send the ads again; if they fail again, report the message.

## SIV504E

**Message:** Ad … not reached before the deadline

**HTTP status:** 504 Gateway Timeout

The deadline came before this ad was placed, so the sieve stopped. A batch is placed together, so its ads are reached or not as one.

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

## SIV620T

**Message:** Setting …=…: …

**HTTP status:** none

A setting, given by a flag or an environment variable, can't be read, or is out of its range.

**What to do:** Correct the setting, as the message says, and start again.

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
