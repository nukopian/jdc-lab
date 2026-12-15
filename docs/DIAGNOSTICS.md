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

## SIV001I

**Message:** sieved started, listening on …; version …

**HTTP status:** none

The service is listening. It isn't ready until it has warmed up (SIV002I).

**What to do:** None.

## SIV002I

**Message:** Ready, warmed up in …

**HTTP status:** none

The service has placed an ad of its own through the sieve, its classifier included, and now answers /v1/parse.

**What to do:** None.

## SIV003I

**Message:** Stopping on …: not ready, taking work for … more, then draining the requests in progress for up to …

**HTTP status:** none

The service had a signal to stop. It answers /v1/ready with 503 at once, so no new work is sent, takes what is sent for the grace (-grace), then finishes what it has.

**What to do:** None.

## SIV004I

**Message:** Stopped

**HTTP status:** none

The requests in progress are answered, and the classifier's session is freed.

**What to do:** None.

## SIV010E

**Message:** Not ready: …

**HTTP status:** 503 Service Unavailable

The service is starting, and hasn't yet warmed up, so it takes no work; or, answering /v1/ready, it is stopping, and takes only what is still sent it.

**What to do:** Send the request to another instance, or again once /v1/ready answers 200.

## SIV020T

**Message:** Can't listen on …: …

**HTTP status:** none

The address can't be listened on: it is taken, or not this machine's.

**What to do:** Choose another address, with -listen or SIEVE_LISTEN, or stop what holds it.

## SIV021T

**Message:** Warm-up failed: …

**HTTP status:** none

An ad the service places to warm up, before it says it is ready, didn't come back placed, so the sieve or its classifier is broken.

**What to do:** Read the message, and the code it gives; check the classifier's files and ONNX Runtime (docs/SETUP.md).

## SIV030W

**Message:** Requests still in progress after …: closed unanswered

**HTTP status:** none

The service had to stop before every request in progress was answered, as its drain time ran out.

**What to do:** Allow a longer drain with -drain or SIEVE_DRAIN, no shorter than -deadline.

## SIV031W

**Message:** Freeing the classifier failed: …

**HTTP status:** none

Stopping, the service couldn't free the classifier's session. It stops anyway; the process's end frees what's left.

**What to do:** None, unless it recurs: then report the message.

## SIV200I

**Message:** Parsed … ads: … ok, … failed, … not reached, in …

**HTTP status:** none

A batch was answered. Each ad's own status is in the answer.

**What to do:** None.

## SIV400E

**Message:** Invalid request: …

**HTTP status:** 400 Bad Request

The batch can't be read as it stands: no ads, an artefact the sieve doesn't know, or an ad with no id.

**What to do:** Correct the request, as the message says, and send it again.

## SIV404E

**Message:** No … here

**HTTP status:** 404 Not Found

The service has nothing at that path: it has /v1/parse, /health and /v1/ready, and / only with -try.

**What to do:** Correct the path.

## SIV405E

**Message:** … takes …, not …

**HTTP status:** 405 Method Not Allowed

The path is the service's, but not for that method. The answer's Allow header lists those it takes.

**What to do:** Use the method the path takes: POST for /v1/parse, GET for the rest.

## SIV408E

**Message:** The body wasn't read before the deadline, …

**HTTP status:** 408 Request Timeout

The caller sent the request's body too slowly to be read within the deadline, so the service stopped waiting for it, rather than hold a slot another request could use.

**What to do:** Send the body at once, as a whole, and check the network between the caller and the service.

## SIV413E

**Message:** The body is larger than the … bytes a request may hold

**HTTP status:** 413 Request Entity Too Large

The request's body is more than the service takes, so it wasn't read.

**What to do:** Send the ads in smaller batches.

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

## SIV503E

**Message:** Busy: all … slots in use

**HTTP status:** 503 Service Unavailable

The service has as many requests in progress as it works on at once, and none finished within the short wait allowed, so it shed this one rather than queue it. The answer carries Retry-After.

**What to do:** Send it again after Retry-After's seconds, with backoff and jitter, or to another instance.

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

## SIV801W

**Message:** Telemetry: …

**HTTP status:** none

OpenTelemetry's SDK couldn't start, or couldn't send its traces or metrics, as to an OTLP endpoint not there. The sieve's answers are unaffected.

**What to do:** Check the OTEL_EXPORTER_OTLP_* settings and the collector they name.

## SIV810W

**Message:** Cache: couldn't …: …

**HTTP status:** none

The cache's store couldn't be read or written, or gave a value that couldn't be read. The sieve worked out the answer as if the cache hadn't had it, so its answers are unaffected, only slower. Logged at most once every ten seconds.

**What to do:** Check the cache's store, and that it is reachable.

## SIV900S

**Message:** Ad …: a panic, recovered: …

**HTTP status:** none

A defect in the sieve: placing this ad panicked. The ad failed, and the sieve carries on.

**What to do:** Report it, with the ad's id: it is always a bug.
