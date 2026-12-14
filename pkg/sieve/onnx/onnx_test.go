package onnx_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	isieve "github.com/nukopian/jdc-lab/internal/sieve"
	"github.com/nukopian/jdc-lab/pkg/sieve"
	"github.com/nukopian/jdc-lab/pkg/sieve/onnx"
)

var dir = filepath.Join("..", "..", "..", "models", "classifier-minilm-l6-six")

func load(t *testing.T) *onnx.Classifier {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, sieve.ManifestFile)); err != nil {
		t.Skipf("no %s: export the classifier and write its manifest (docs/SETUP.md)", filepath.Join(dir, sieve.ManifestFile))
	}
	c, err := onnx.Load(dir)
	if err != nil && strings.Contains(err.Error(), "ONNX Runtime") {
		t.Skipf("no ONNX Runtime: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

const html = `<p>Intro line about the job here today.</p>
<p><strong>Our Corner</strong></p>
<p>You will greet visitors and answer the phone.</p>
<p>You will need a year's experience on a reception desk.</p>`

// With the classifier, the library places an ad's lines as the lab's
// sieve does with it.
func TestWithClassifier(t *testing.T) {
	c := load(t)
	if !strings.HasPrefix(c.ID(), "classifier-minilm-l6-six sha256:") {
		t.Errorf("id %q, want the folder and the model's checksum", c.ID())
	}
	s, err := sieve.New(sieve.Options{Classifier: c})
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.Parse(context.Background(), sieve.Request{
		Ads:  []sieve.Ad{{ID: "1", Title: "Receptionist", HTML: html}},
		Want: []sieve.Artefact{sieve.Chunks},
	})
	if err != nil {
		t.Fatal(err)
	}
	o := isieve.Options{Classify: func(hs, ts []string) ([][]string, error) {
		return c.Rank(context.Background(), hs, ts)
	}}
	want, err := o.OfAd(ads.Ad{ID: "1", Title: "Receptionist", HTML: html})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Ads[0].Chunks
	if len(got) != len(want.Chunks) {
		t.Fatalf("%d chunks, want the lab's %d", len(got), len(want.Chunks))
	}
	for i, c := range want.Chunks {
		if got[i].Kind != string(c.Kind) || got[i].Text != c.Text {
			t.Errorf("chunk %d: %+v, want the lab's %+v", i, got[i], c)
		}
	}
}

func TestRankDone(t *testing.T) {
	c := load(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Rank(ctx, []string{""}, []string{"a line"}); err == nil {
		t.Error("ctx done: no error")
	}
}

func TestOptionsFromEnv(t *testing.T) {
	t.Setenv(onnx.EnvClassifier, "")
	t.Setenv(onnx.EnvLearned, "")
	o, done, err := onnx.OptionsFromEnv()
	if err != nil || o.Classifier != nil || o.Learned != nil {
		t.Errorf("nothing set: %+v, %v; want rules alone", o, err)
	}
	done()
	t.Setenv(onnx.EnvLearned, filepath.Join(t.TempDir(), "none.txt"))
	if _, _, err := onnx.OptionsFromEnv(); err == nil {
		t.Error("learned headings missing: no error")
	}
}
