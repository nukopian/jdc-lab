package sieve

import (
	"fmt"
	"net/http"
)

// A Severity says how bad a diagnostic is, as a letter, in the style of
// IBM's mainframe messages.
type Severity byte

const (
	Information Severity = 'I' // nothing wrong
	Warning     Severity = 'W' // done, with a caveat
	Error       Severity = 'E' // this request or ad failed; the sieve is fine
	Severe      Severity = 'S' // the sieve lost a function, and carries on
	Terminating Severity = 'T' // the process can't go on
)

// A Code is one kind of diagnostic: its number, severity and meaning,
// registered once and never used for anything else.
//
// The numbers come in blocks, by subject, using HTTP's number where
// the meaning agrees: 000 to 099 starting and stopping, 200 to 299
// success, 400 to 499 the caller's errors, 500 to 599 the sieve's own,
// 600 to 699 artefacts and configuration, 700 to 799 the sieve's
// processing, banded by stage, 800 to 899 telemetry and the cache, and 900 to 999
// defects.
type Code struct {
	// Name is the variable the code is held in, as Go code names it.
	Name     string
	Number   int
	Severity Severity
	// Status is the HTTP status a request that fails with the code
	// answers with: the code's number where that's a status, or 0 for a
	// code that never sets one.
	Status int
	// Template is the message, its inserts in fmt's verbs: ids, counts
	// and sizes, never an ad's text.
	Template string
	// Meaning and Action say what the code means and what to do about
	// it, for the manual of codes.
	Meaning, Action string
}

// String gives the code as SIVnnnS, such as SIV504E.
func (c Code) String() string {
	return fmt.Sprintf("SIV%03d%c", c.Number, c.Severity)
}

// With gives a diagnostic of the code, its message made from the
// template and args.
func (c Code) With(args ...any) *Diagnostic {
	return &Diagnostic{Code: c, Message: fmt.Sprintf(c.Template, args...)}
}

// Wrap gives a diagnostic of the code with err as its cause, for
// errors.Unwrap: the errors of the sieve's dependencies never surface
// as they are.
func (c Code) Wrap(err error, args ...any) *Diagnostic {
	d := c.With(args...)
	d.Err = err
	return d
}

// A Diagnostic is a code and its message: an error, whose code a
// caller finds with errors.As.
type Diagnostic struct {
	Code    Code
	Message string
	// Err is what caused it, if anything did.
	Err error
}

func (d *Diagnostic) Error() string { return d.Code.String() + " " + d.Message }

func (d *Diagnostic) Unwrap() error { return d.Err }

var registry []Code

// register adds a code to the registry, its status the code's number
// where that's an HTTP status, and gives it back.
func register(c Code) Code {
	if c.Status == 0 && c.Number >= 400 && c.Number < 600 && http.StatusText(c.Number) != "" {
		c.Status = c.Number
	}
	registry = append(registry, c)
	return c
}

// Codes gives every registered code, in the order registered.
func Codes() []Code { return append([]Code(nil), registry...) }

// The codes. Add one with register, beside those of its block, and
// regenerate docs/DIAGNOSTICS.md (go test ./pkg/sieve -update).
var (
	Started = register(Code{
		Name: "Started", Number: 1, Severity: Information,
		Template: "sieved started, listening on %s; version %s",
		Meaning:  "The service is listening. It isn't ready until it has warmed up (SIV002I).",
		Action:   "None.",
	})
	Ready = register(Code{
		Name: "Ready", Number: 2, Severity: Information,
		Template: "Ready, warmed up in %s",
		Meaning:  "The service has placed an ad of its own through the sieve, its classifier included, and now answers /v1/parse.",
		Action:   "None.",
	})
	Stopping = register(Code{
		Name: "Stopping", Number: 3, Severity: Information,
		Template: "Stopping on %s: not ready, taking work for %s more, then draining the requests in progress for up to %s",
		Meaning:  "The service had a signal to stop. It answers /v1/ready with 503 at once, so no new work is sent, takes what is sent for the grace (-grace), then finishes what it has.",
		Action:   "None.",
	})
	Stopped = register(Code{
		Name: "Stopped", Number: 4, Severity: Information,
		Template: "Stopped",
		Meaning:  "The requests in progress are answered, and the classifier's session is freed.",
		Action:   "None.",
	})
	NotReady = register(Code{
		Name: "NotReady", Number: 10, Severity: Error, Status: http.StatusServiceUnavailable,
		Template: "Not ready: %s",
		Meaning:  "The service is starting, and hasn't yet warmed up, so it takes no work; or, answering /v1/ready, it is stopping, and takes only what is still sent it.",
		Action:   "Send the request to another instance, or again once /v1/ready answers 200.",
	})
	CantListen = register(Code{
		Name: "CantListen", Number: 20, Severity: Terminating,
		Template: "Can't listen on %s: %v",
		Meaning:  "The address can't be listened on: it is taken, or not this machine's.",
		Action:   "Choose another address, with -listen or SIEVE_LISTEN, or stop what holds it.",
	})
	WarmUpFailed = register(Code{
		Name: "WarmUpFailed", Number: 21, Severity: Terminating,
		Template: "Warm-up failed: %v",
		Meaning:  "An ad the service places to warm up, before it says it is ready, didn't come back placed, so the sieve or its classifier is broken.",
		Action:   "Read the message, and the code it gives; check the classifier's files and ONNX Runtime (docs/SETUP.md).",
	})
	ShutdownTimedOut = register(Code{
		Name: "ShutdownTimedOut", Number: 30, Severity: Warning,
		Template: "Requests still in progress after %s: closed unanswered",
		Meaning:  "The service had to stop before every request in progress was answered, as its drain time ran out.",
		Action:   "Allow a longer drain with -drain or SIEVE_DRAIN, no shorter than -deadline.",
	})
	CloseFailed = register(Code{
		Name: "CloseFailed", Number: 31, Severity: Warning,
		Template: "Freeing the classifier failed: %v",
		Meaning:  "Stopping, the service couldn't free the classifier's session. It stops anyway; the process's end frees what's left.",
		Action:   "None, unless it recurs: then report the message.",
	})
	Parsed = register(Code{
		Name: "Parsed", Number: 200, Severity: Information,
		Template: "Parsed %d ads: %d ok, %d failed, %d not reached, in %s",
		Meaning:  "A batch was answered. Each ad's own status is in the answer.",
		Action:   "None.",
	})
	InvalidRequest = register(Code{
		Name: "InvalidRequest", Number: 400, Severity: Error,
		Template: "Invalid request: %s",
		Meaning:  "The batch can't be read as it stands: no ads, an artefact the sieve doesn't know, or an ad with no id.",
		Action:   "Correct the request, as the message says, and send it again.",
	})
	NotFound = register(Code{
		Name: "NotFound", Number: 404, Severity: Error,
		Template: "No %s here",
		Meaning:  "The service has nothing at that path: it has /v1/parse, /health and /v1/ready, and / only with -try.",
		Action:   "Correct the path.",
	})
	MethodNotAllowed = register(Code{
		Name: "MethodNotAllowed", Number: 405, Severity: Error,
		Template: "%s takes %s, not %s",
		Meaning:  "The path is the service's, but not for that method. The answer's Allow header lists those it takes.",
		Action:   "Use the method the path takes: POST for /v1/parse, GET for the rest.",
	})
	BodyTimedOut = register(Code{
		Name: "BodyTimedOut", Number: 408, Severity: Error,
		Template: "The body wasn't read before the deadline, %s",
		Meaning:  "The caller sent the request's body too slowly to be read within the deadline, so the service stopped waiting for it, rather than hold a slot another request could use.",
		Action:   "Send the body at once, as a whole, and check the network between the caller and the service.",
	})
	BodyTooLarge = register(Code{
		Name: "BodyTooLarge", Number: 413, Severity: Error,
		Template: "The body is larger than the %d bytes a request may hold",
		Meaning:  "The request's body is more than the service takes, so it wasn't read.",
		Action:   "Send the ads in smaller batches.",
	})
	Unparseable = register(Code{
		Name: "Unparseable", Number: 422, Severity: Error,
		Template: "Ad %s has no text to place",
		Meaning:  "The ad has neither a title nor a word in its description, so there is nothing to place. The others in the batch are unaffected.",
		Action:   "Send the ad with its title and description; sent as it is, it gives the same answer.",
	})
	CallerGone = register(Code{
		Name: "CallerGone", Number: 499, Severity: Information,
		Template: "Ad %s not reached: the caller has gone",
		Meaning:  "The caller stopped waiting, by hanging up or by cancelling, before this ad was placed, so the sieve stopped. Nothing is wrong with the sieve, and no one is left to answer, so it has no HTTP status. It is told apart from SIV504E so that a count of that code measures the sieve being too slow.",
		Action:   "None: the caller chose to stop. Send the ads again if they are still wanted.",
	})
	InternalError = register(Code{
		Name: "InternalError", Number: 500, Severity: Error,
		Template: "Ad %s could not be placed: %v",
		Meaning:  "The sieve, or something it runs, such as its classifier, failed while placing the batch, so none of its ads were placed. It is not the caller's fault.",
		Action:   "Send the ads again; if they fail again, report the message.",
	})
	Busy = register(Code{
		Name: "Busy", Number: 503, Severity: Error,
		Template: "Busy: all %d slots in use",
		Meaning:  "The service has as many requests in progress as it works on at once, and none finished within the short wait allowed, so it shed this one rather than queue it. The answer carries Retry-After.",
		Action:   "Send it again after Retry-After's seconds, with backoff and jitter, or to another instance.",
	})
	DeadlineReached = register(Code{
		Name: "DeadlineReached", Number: 504, Severity: Error,
		Template: "Ad %s not reached before the deadline",
		Meaning:  "The deadline came before this ad was placed, so the sieve stopped. A batch is placed together, so its ads are reached or not as one.",
		Action:   "Send the ads not reached again, or allow more time.",
	})
	ChecksumMismatch = register(Code{
		Name: "ChecksumMismatch", Number: 601, Severity: Terminating,
		Template: "Artefact %s has checksum %s, not the manifest's %s",
		Meaning:  "An artefact differs from the one its manifest names, so the version stamp would not say what shaped the answers.",
		Action:   "Supply the artefact the manifest names, or the manifest that goes with it.",
	})
	ArtefactMissing = register(Code{
		Name: "ArtefactMissing", Number: 602, Severity: Terminating,
		Template: "Artefact %s can't be read: %v",
		Meaning:  "An artefact, or the manifest of checksums beside it, is missing, can't be read, or isn't in the manifest.",
		Action:   "Supply it at the path given, with its line in the manifest, or build the sieve without it.",
	})
	InvalidSetting = register(Code{
		Name: "InvalidSetting", Number: 620, Severity: Terminating,
		Template: "Setting %s=%q: %s",
		Meaning:  "A setting, given by a flag or an environment variable, can't be read, or is out of its range.",
		Action:   "Correct the setting, as the message says, and start again.",
	})
	NoClassifier = register(Code{
		Name: "NoClassifier", Number: 610, Severity: Warning,
		Template: "No classifier: placing by rules alone",
		Meaning:  "The sieve was built without a classifier, so lines the rules can't place are left uncategorised.",
		Action:   "None, if rules alone are wanted; otherwise pass a classifier in.",
	})
	TelemetryFailed = register(Code{
		Name: "TelemetryFailed", Number: 801, Severity: Warning,
		Template: "Telemetry: %v",
		Meaning:  "OpenTelemetry's SDK couldn't start, or couldn't send its traces or metrics, as to an OTLP endpoint not there. The sieve's answers are unaffected.",
		Action:   "Check the OTEL_EXPORTER_OTLP_* settings and the collector they name.",
	})
	CacheFailed = register(Code{
		Name: "CacheFailed", Number: 810, Severity: Warning,
		Template: "Cache: couldn't %s: %v",
		Meaning:  "The cache's store couldn't be read or written, or gave a value that couldn't be read. The sieve worked out the answer as if the cache hadn't had it, so its answers are unaffected, only slower. Logged at most once every ten seconds.",
		Action:   "Check the cache's store, and that it is reachable.",
	})
	PanicRecovered = register(Code{
		Name: "PanicRecovered", Number: 900, Severity: Severe,
		Template: "Ad %s: a panic, recovered: %v",
		Meaning:  "A defect in the sieve: placing this ad panicked. The ad failed, and the sieve carries on.",
		Action:   "Report it, with the ad's id: it is always a bug.",
	})
)
