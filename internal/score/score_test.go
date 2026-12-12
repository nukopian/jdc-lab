package score

import (
	"testing"
)

func TestSixMergesThePairsOnly(t *testing.T) {
	for k, want := range map[string]string{
		"role": "role", "responsibilities": "role",
		"requirements": "requirements", "desirable": "requirements",
		"summary": "summary", "benefits": "benefits", "details": "details", "boilerplate": "boilerplate",
	} {
		if got := Six(k); got != want {
			t.Errorf("Six(%q) = %q, want %q", k, got, want)
		}
	}
}
