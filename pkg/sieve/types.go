package sieve

// An Artefact is something Parse can give back for an ad. A caller
// names the artefacts it wants, and gets only those.
type Artefact string

const (
	// Text is the job description to embed: the title, then the
	// summary, role, responsibilities, requirements and benefits, each
	// a paragraph, in that order. The rules for joining the chunks live
	// here, not in every caller.
	Text Artefact = "text"
	// Chunks are the pieces the text is made from, and those left out,
	// each with its kind and what is done with it.
	Chunks Artefact = "chunks"
	// Facts are the facts the ad states, such as its pay, hours and
	// work pattern, each with its values.
	Facts Artefact = "facts"
)

// Artefacts are every artefact Parse knows, in the order a result
// gives them.
var Artefacts = []Artefact{Text, Chunks, Facts}

// An Ad is one job ad, as a caller sends it.
type Ad struct {
	// ID is the caller's, and comes back with the ad's result.
	ID string `json:"id"`
	// Title is the job's title, as the ad's title field gives it.
	Title string `json:"title"`
	// HTML is the ad's description, as written.
	HTML string `json:"html"`
	// Location is where the job is, as the ad gives it, if it does.
	Location string `json:"location,omitempty"`
}

// A Request is a batch of ads, and the artefacts wanted for each. A
// batch of one is still a batch.
type Request struct {
	Ads  []Ad       `json:"ads"`
	Want []Artefact `json:"want"`
}

// A Status says how an ad in a batch fared.
type Status string

const (
	// OK means the ad was placed, and its artefacts are there.
	OK Status = "ok"
	// Failed means the ad could not be placed; its Code says why. The
	// others in the batch are unaffected.
	Failed Status = "failed"
	// NotReached means the deadline came before the ad was placed. The
	// caller can send it again.
	NotReached Status = "not_reached"
)

// A Result is a batch's answer: the version stamp that covers every ad
// in it, and an answer for each ad, in the request's order.
type Result struct {
	Version string     `json:"version"`
	Ads     []AdResult `json:"ads"`
}

// An AdResult is one ad's answer: its status, a diagnostic's code and
// message if it wasn't OK, and the artefacts asked for if it was.
type AdResult struct {
	ID      string  `json:"id"`
	Status  Status  `json:"status"`
	Code    string  `json:"code,omitempty"`
	Message string  `json:"message,omitempty"`
	Text    string  `json:"text,omitempty"`
	Chunks  []Chunk `json:"chunks,omitempty"`
	Facts   []Fact  `json:"facts,omitempty"`
}

// A Use says what is done with a chunk.
type Use string

const (
	Embed    Use = "embed"     // embedded, as the job's own text
	Metadata Use = "metadata"  // kept as metadata: the details
	LeaveOut Use = "leave out" // left out: boilerplate and the like
)

// A Chunk is one part of an ad: its kind, such as "summary" or
// "boilerplate", its heading, if it has one, what is done with it, its
// text, a line each, and about how many tokens the text is.
type Chunk struct {
	Kind    string `json:"kind"`
	Heading string `json:"heading,omitempty"`
	Use     Use    `json:"use"`
	Text    string `json:"text"`
	Tokens  int    `json:"tokens"`
}

// A Fact is a fact an ad states: its kind, such as "pay" or "pattern",
// the text that states it, and its values, such as pay's min, max,
// currency, period and basis.
type Fact struct {
	Kind   string            `json:"kind"`
	Text   string            `json:"text"`
	Values map[string]string `json:"values,omitempty"`
}
