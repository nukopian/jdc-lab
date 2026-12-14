package sieve_test

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/pkg/sieve"
)

var update = flag.Bool("update", false, "write docs/DIAGNOSTICS.md from the registry")

const manualPath = "../../docs/DIAGNOSTICS.md"

func TestCodes(t *testing.T) {
	seen := map[int]bool{}
	for _, c := range sieve.Codes() {
		if seen[c.Number] {
			t.Errorf("%v: number used twice", c)
		}
		seen[c.Number] = true
		if c.Number < 0 || c.Number > 999 || !strings.ContainsRune("IWEST", rune(c.Severity)) {
			t.Errorf("%v: not SIVnnnS with a severity of I, W, E, S or T", c)
		}
		if c.Status != 0 && http.StatusText(c.Status) == "" {
			t.Errorf("%v: status %d isn't HTTP's", c, c.Status)
		}
		if http.StatusText(c.Number) != "" && c.Number >= 400 && c.Number < 600 && c.Status != c.Number {
			t.Errorf("%v: numbered as HTTP's %d, but answers %d", c, c.Number, c.Status)
		}
		if c.Name == "" || c.Template == "" || c.Meaning == "" || c.Action == "" {
			t.Errorf("%v: a name, template, meaning or action missing", c)
		}
	}
}

// Every code registered is used, outside the tests, somewhere in pkg/.
// (Every code used is registered, as a Code is made only by register.)
func TestCodesUsed(t *testing.T) {
	var src bytes.Buffer
	err := filepath.WalkDir("..", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		b, err := os.ReadFile(path)
		src.Write(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range sieve.Codes() {
		// One use is the code's declaration, and one its name's string.
		if n := len(regexp.MustCompile(`\b`+c.Name+`\b`).FindAll(src.Bytes(), -1)); n < 3 {
			t.Errorf("%v (%s) registered, but never used", c, c.Name)
		}
	}
}

func TestDiagnostic(t *testing.T) {
	cause := errors.New("cause")
	err := fmt.Errorf("parsing: %w", sieve.Unparseable.Wrap(cause, "42", cause))
	var d *sieve.Diagnostic
	if !errors.As(err, &d) || d.Code != sieve.Unparseable || !errors.Is(err, cause) {
		t.Fatalf("%v: the diagnostic or its cause not found", err)
	}
	if want := "SIV422E Ad 42 could not be placed: cause"; d.Error() != want {
		t.Errorf("%q, want %q", d.Error(), want)
	}
}

// docs/DIAGNOSTICS.md is the registry, as a manual.
func TestManual(t *testing.T) {
	var b strings.Builder
	b.WriteString(`# Diagnostics

Every message the sieve gives has a code, ` + "`SIVnnnS`" + `: ` + "`SIV`" + `, a
number, and a severity letter. This manual is generated from the
registry in ` + "`pkg/sieve/diagnostics.go`" + ` by ` + "`go test ./pkg/sieve -update`" + `;
don't edit it by hand.

| Letter | Severity |
| --- | --- |
| I | Information: nothing wrong |
| W | Warning: done, with a caveat |
| E | Error: this request or ad failed; the sieve is fine |
| S | Severe: the sieve lost a function, and carries on |
| T | Terminating: the process can't go on |
`)
	for _, c := range sieve.Codes() {
		status := "none"
		if c.Status != 0 {
			status = fmt.Sprintf("%d %s", c.Status, http.StatusText(c.Status))
		}
		fmt.Fprintf(&b, "\n## %v\n\n**Message:** %s\n\n**HTTP status:** %s\n\n%s\n\n**What to do:** %s\n",
			c, strings.ReplaceAll(c.Template, "%s", "…"), status, c.Meaning, c.Action)
	}
	got := regexp.MustCompile(`%[a-z]`).ReplaceAllString(b.String(), "…")
	if *update {
		if err := os.WriteFile(manualPath, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(manualPath)
	if err != nil || string(want) != got {
		t.Errorf("%s isn't the registry's: go test ./pkg/sieve -update (%v)", manualPath, err)
	}
}
