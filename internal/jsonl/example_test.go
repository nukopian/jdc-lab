package jsonl_test

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/nukopian/jdc-lab/internal/jsonl"
)

func Example() {
	dir, err := os.MkdirTemp("", "jsonl")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "labels.jsonl")

	type label struct {
		ID   string `json:"id"`
		Kind string `json:"kind"`
	}
	if err := jsonl.Write(path, []label{{"225657272:3", "role"}, {"225657272:4", "benefits"}}); err != nil {
		log.Fatal(err)
	}
	labels, err := jsonl.Read[label](path)
	if err != nil {
		log.Fatal(err)
	}
	for _, l := range labels {
		fmt.Println(l.ID, l.Kind)
	}
	// Output:
	// 225657272:3 role
	// 225657272:4 benefits
}
