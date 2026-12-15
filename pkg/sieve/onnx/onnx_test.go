package onnx_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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
	t.Setenv(onnx.EnvPlaces, "")
	o, done, err := onnx.OptionsFromEnv()
	if err != nil || o.Classifier != nil || o.Learned != nil {
		t.Errorf("nothing set: %+v, %v; want rules alone", o, err)
	}
	done()
	t.Setenv(onnx.EnvLearned, filepath.Join(t.TempDir(), "none.txt"))
	if _, _, err := onnx.OptionsFromEnv(); err == nil {
		t.Error("learned headings missing: no error")
	}
	t.Setenv(onnx.EnvLearned, "")
	places := filepath.Join(t.TempDir(), "places.txt")
	if err := os.WriteFile(places, []byte("Leeds\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(onnx.EnvPlaces, places)
	if o, _, err := onnx.OptionsFromEnv(); err != nil || string(o.Places) != "Leeds\n" {
		t.Errorf("places set: %q, %v", o.Places, err)
	}
}

// The id changes with any of the classifier's files, not the model
// alone: labels in another order give other answers.
func TestIDCoversEveryFile(t *testing.T) {
	c := load(t)
	moved := filepath.Join(t.TempDir(), filepath.Base(dir))
	if err := os.Mkdir(moved, 0o755); err != nil {
		t.Fatal(err)
	}
	labels, err := os.ReadFile(filepath.Join(dir, "labels.txt"))
	if err != nil {
		t.Fatal(err)
	}
	ls := strings.Fields(string(labels))
	slices.Reverse(ls)
	reversed := strings.Join(ls, "\n") + "\n"
	sums, err := os.ReadFile(filepath.Join(dir, sieve.ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	var manifest strings.Builder
	for line := range strings.Lines(string(sums)) {
		if strings.HasSuffix(strings.TrimSpace(line), "labels.txt") {
			line = fmt.Sprintf("%x  labels.txt\n", sha256.Sum256([]byte(reversed)))
		}
		manifest.WriteString(line)
	}
	for name, body := range map[string]string{"labels.txt": reversed, sieve.ManifestFile: manifest.String()} {
		if err := os.WriteFile(filepath.Join(moved, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"model.onnx", "vocab.txt"} {
		abs, _ := filepath.Abs(filepath.Join(dir, name))
		if err := os.Symlink(abs, filepath.Join(moved, name)); err != nil {
			t.Fatal(err)
		}
	}
	c2, err := onnx.Load(moved)
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	if c.ID() == c2.ID() {
		t.Errorf("labels reordered, id unchanged: %q", c.ID())
	}
}

// The classifier's threads are a setting, as ONNX Runtime otherwise
// takes the machine's cores, not a container's share; they change how
// fast it runs, never what it answers, so the id stays.
func TestThreads(t *testing.T) {
	c := load(t)
	one, err := onnx.Load(dir, onnx.Threads(1))
	if err != nil {
		t.Fatal(err)
	}
	defer one.Close()
	if one.ID() != c.ID() {
		t.Errorf("one thread: id %q, want %q", one.ID(), c.ID())
	}
	hs, ts := []string{"", "Benefits"}, []string{"You will greet visitors.", "28 days holiday"}
	want, err := c.Rank(context.Background(), hs, ts)
	if err != nil {
		t.Fatal(err)
	}
	got, err := one.Rank(context.Background(), hs, ts)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("one thread: %v, want %v", got, want)
	}
}

// A setting that can't be read is refused, whether or not the
// classifier is configured, as SIV620T.
func TestOptionsFromEnvThreads(t *testing.T) {
	t.Setenv(onnx.EnvClassifier, "")
	t.Setenv(onnx.EnvLearned, "")
	t.Setenv(onnx.EnvPlaces, "")
	for _, v := range []string{"two", "-1"} {
		t.Setenv(onnx.EnvThreads, v)
		_, _, err := onnx.OptionsFromEnv()
		if d, ok := errors.AsType[*sieve.Diagnostic](err); !ok || d.Code != sieve.InvalidSetting {
			t.Errorf("%s=%s: %v, want %v", onnx.EnvThreads, v, err, sieve.InvalidSetting)
		}
	}
	t.Setenv(onnx.EnvThreads, "2")
	if _, _, err := onnx.OptionsFromEnv(); err != nil {
		t.Errorf("%s=2: %v", onnx.EnvThreads, err)
	}
}
