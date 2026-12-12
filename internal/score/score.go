// Package score holds how kinds are compared in six, docs/KINDS.md's
// eight with the role taking in the responsibilities and the
// requirements the desirable (Six), as the sieve places lines and its
// learned headings are kept. It scored roadmap 2026-0040's test set too,
// weighting each flag's judged lines back to all its lines, until that
// went with the chunker (roadmap 2026-0111).
package score

// Six returns kind in six kinds: the role for the responsibilities, the
// requirements for the desirable, and any other kind as it is.
func Six(kind string) string {
	switch kind {
	case "responsibilities":
		return "role"
	case "desirable":
		return "requirements"
	}
	return kind
}
