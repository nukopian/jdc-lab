package sieve_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/nukopian/jdc-lab/pkg/sieve"
)

func TestChecked(t *testing.T) {
	dir := t.TempDir()
	write := func(name, s string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	code := func(err error) string {
		if d, ok := errors.AsType[*sieve.Diagnostic](err); ok {
			return d.Code.String()
		}
		return "no diagnostic"
	}
	if _, err := sieve.Checked(dir); code(err) != sieve.ArtefactMissing.String() {
		t.Errorf("no manifest: %v, want %v", err, sieve.ArtefactMissing)
	}
	write("a.txt", "a\n")
	// sha256 of "a\n".
	write(sieve.ManifestFile, "87428fc522803d31065e7bce3cf03fe475096631e5e07bbd7a0fde60c4cf25c7  a.txt\n")
	sums, err := sieve.Checked(dir, "a.txt")
	if err != nil || sums["a.txt"] == "" {
		t.Errorf("a file that matches: %v, %v", sums, err)
	}
	if _, err := sieve.Checked(dir, "b.txt"); code(err) != sieve.ArtefactMissing.String() {
		t.Errorf("a file not in the manifest: %v, want %v", err, sieve.ArtefactMissing)
	}
	write("a.txt", "changed\n")
	if _, err := sieve.Checked(dir, "a.txt"); code(err) != sieve.ChecksumMismatch.String() {
		t.Errorf("a file changed: %v, want %v", err, sieve.ChecksumMismatch)
	}
}
