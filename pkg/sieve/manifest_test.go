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

// The manifest is read as sha256sum and shasum write it, in text or
// binary mode; a file named twice, or outside the folder, is refused,
// as either line could be the one meant.
func TestCheckedManifestForms(t *testing.T) {
	const sum = "87428fc522803d31065e7bce3cf03fe475096631e5e07bbd7a0fde60c4cf25c7" // of "a\n"
	for name, c := range map[string]struct {
		manifest string
		ok       bool
	}{
		"text mode":         {sum + "  a.txt\n", true},
		"binary mode":       {sum + " *a.txt\n", true},
		"in a folder":       {sum + "  sub/a.txt\n", true},
		"named twice":       {"0000  sub/a.txt\n" + sum + "  sub/a.txt\n", false},
		"named twice alike": {sum + "  sub/a.txt\n" + sum + " *sub/a.txt\n", false},
		"outside":           {sum + "  ../a.txt\n", false},
	} {
		dir := t.TempDir()
		for _, f := range []string{"a.txt", "sub/a.txt", "../a.txt"} {
			os.MkdirAll(filepath.Join(dir, filepath.Dir(f)), 0o755)
			if err := os.WriteFile(filepath.Join(dir, f), []byte("a\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, sieve.ManifestFile), []byte(c.manifest), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := sieve.Checked(dir)
		if (err == nil) != c.ok {
			t.Errorf("%s: %v, want ok %t", name, err, c.ok)
		}
	}
}
