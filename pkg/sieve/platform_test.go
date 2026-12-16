package sieve

import "testing"

// A verdict kept on one platform is never another's: the same quantised
// classifier can rank a line differently on another CPU, as parsnip
// found.
func TestVerdictKeyNamesThePlatform(t *testing.T) {
	arm := verdictKey("minilm sha256:abc", "linux/arm64", "Requirements", "A forklift licence")
	amd := verdictKey("minilm sha256:abc", "linux/amd64", "Requirements", "A forklift licence")
	if arm == amd {
		t.Errorf("the same key on two platforms: %s", arm)
	}
}
