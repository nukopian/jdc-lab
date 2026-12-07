package jsonl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type rec struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func TestWriteThenReadGivesTheSameValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.jsonl")
	in := []rec{{"1:1", "Pay <£30k> & more"}, {"1:2", ""}}
	if err := Write(path, in); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "<£30k> & more") {
		t.Errorf("Write escaped the text: %s", b)
	}
	out, err := Read[rec](path)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || out[0] != in[0] || out[1] != in[1] {
		t.Errorf("read %+v, want %+v", out, in)
	}
}

func TestReadNamesTheBadLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.jsonl")
	if err := os.WriteFile(path, []byte("{\"id\":\"a\"}\nnot json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Read[rec](path)
	if err == nil || !strings.Contains(err.Error(), "bad.jsonl:2:") {
		t.Errorf("got %v, want an error naming line 2", err)
	}
}
