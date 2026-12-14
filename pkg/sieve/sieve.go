package sieve

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"slices"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/sections"
	isieve "github.com/nukopian/jdc-lab/internal/sieve"
)

// A Classifier places the lines the sieve's rules leave: for each text,
// read with its heading, it gives the kinds the sieve knows, likeliest
// first. It is passed in, so the sieve stays plain Go; pkg/sieve/onnx
// has one, run by ONNX Runtime.
type Classifier interface {
	Rank(ctx context.Context, headings, texts []string) ([][]string, error)
	// ID names the classifier's model for the version stamp: it must
	// change whenever the model does, as a checksum of it would.
	ID() string
}

// Options say how a sieve is built. The zero value is a sieve on rules
// alone.
type Options struct {
	// Classifier, if set, places what the rules leave; without it,
	// those lines are uncategorised.
	Classifier Classifier
	// Learned, if set, are the headings learned from the classifier's
	// labels, as their file has them: a heading's key, a tab and its
	// kind, a line each. The sieve places the lines under them before
	// the classifier is asked.
	Learned []byte
	// Logger takes the sieve's warnings; nil means slog.Default().
	Logger *slog.Logger
}

// A Sieve places ads' lines, as its options say. It is safe for use by
// several goroutines at once, if its classifier is.
type Sieve struct {
	o       Options
	learned map[string]sections.Kind
	version string
}

// New builds a sieve from its options, or says why it can't.
func New(o Options) (*Sieve, error) {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	s := &Sieve{o: o}
	stamp := []string{"sieve " + buildVersion()}
	if o.Learned != nil {
		m, err := isieve.ReadLearned(bytes.NewReader(o.Learned))
		if err != nil {
			return nil, InvalidRequest.Wrap(err, "learned headings: "+err.Error())
		}
		s.learned = m
		sum := sha256.Sum256(o.Learned)
		stamp = append(stamp, "learned sha256:"+hex.EncodeToString(sum[:6]))
	}
	if o.Classifier != nil {
		stamp = append(stamp, "classifier "+o.Classifier.ID())
	} else {
		d := NoClassifier.With()
		o.Logger.Warn(d.Message, "code", d.Code.String())
	}
	s.version = strings.Join(stamp, "; ")
	return s, nil
}

// Version is the stamp every answer of the sieve carries: the sieve's
// version, and the learned headings' and the classifier's, if it has
// them. The same ad and the same stamp always give the same answer.
func (s *Sieve) Version() string { return s.version }

// buildVersion is the module's version, if the sieve is built as a
// dependency, or its commit, if it's built in its own repository.
func buildVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "devel"
	}
	for _, d := range bi.Deps {
		if d.Path == "github.com/nukopian/jdc-lab" {
			return d.Version
		}
	}
	v := "devel"
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			v += "+" + s.Value[:min(12, len(s.Value))]
		case "vcs.modified":
			if s.Value == "true" {
				v += "-dirty"
			}
		}
	}
	return v
}

var tracer = otel.Tracer("github.com/nukopian/jdc-lab/pkg/sieve")

// Parse places a batch of ads' lines, and gives each ad's status and
// the artefacts asked for. Its error is a request that can't be read as
// it stands, InvalidRequest; an ad that fails, or isn't reached before
// ctx's deadline, has its own status, and the others are unaffected.
func (s *Sieve) Parse(ctx context.Context, r Request) (Result, error) {
	ctx, span := tracer.Start(ctx, "sieve.Parse")
	defer span.End()
	span.SetAttributes(attribute.Int("sieve.ads", len(r.Ads)), attribute.String("sieve.version", s.version))
	if err := check(r); err != nil {
		span.SetStatus(codes.Error, err.Error())
		return Result{}, err
	}
	res := Result{Version: s.version, Ads: make([]AdResult, len(r.Ads))}
	if err := ctx.Err(); err != nil {
		for i, a := range r.Ads {
			res.Ads[i] = failed(a.ID, NotReached, DeadlineReached.Wrap(err, a.ID))
		}
		return res, nil
	}
	cas, err := s.place(ctx, r.Ads)
	if err != nil {
		// One ad may have failed the batch: place each alone, so that
		// only it fails.
		for i, a := range r.Ads {
			res.Ads[i] = s.alone(ctx, a, r.Want)
		}
	} else {
		for i, ca := range cas {
			res.Ads[i] = result(ca, r.Want)
		}
	}
	n := map[Status]int{}
	for _, a := range res.Ads {
		n[a.Status]++
	}
	span.SetAttributes(attribute.Int("sieve.ok", n[OK]), attribute.Int("sieve.failed", n[Failed]),
		attribute.Int("sieve.not_reached", n[NotReached]))
	return res, nil
}

// check says whether a request can be read as it stands.
func check(r Request) error {
	if len(r.Ads) == 0 {
		return InvalidRequest.With("no ads")
	}
	if len(r.Want) == 0 {
		return InvalidRequest.With("no artefacts wanted")
	}
	for _, w := range r.Want {
		if !slices.Contains(Artefacts, w) {
			return InvalidRequest.With(fmt.Sprintf("no artefact %q", w))
		}
	}
	for i, a := range r.Ads {
		if a.ID == "" {
			return InvalidRequest.With(fmt.Sprintf("ad %d has no id", i))
		}
	}
	return nil
}

// alone places one ad by itself, giving its result, a failure if it
// fails or panics, or NotReached if ctx is done.
func (s *Sieve) alone(ctx context.Context, a Ad, want []Artefact) AdResult {
	if err := ctx.Err(); err != nil {
		return failed(a.ID, NotReached, DeadlineReached.Wrap(err, a.ID))
	}
	cas, err := s.place(ctx, []Ad{a})
	switch {
	case err == nil:
		return result(cas[0], want)
	case ctx.Err() != nil:
		return failed(a.ID, NotReached, DeadlineReached.Wrap(ctx.Err(), a.ID))
	default:
		if d, ok := errors.AsType[*Diagnostic](err); ok {
			return failed(a.ID, Failed, d)
		}
		return failed(a.ID, Failed, Unparseable.Wrap(err, a.ID, err))
	}
}

// place places the ads' lines together, so that the classifier is
// asked of all their lines left at once. A panic is a PanicRecovered.
func (s *Sieve) place(ctx context.Context, as []Ad) (out []chunk.Ad, err error) {
	defer func() {
		if p := recover(); p != nil {
			id := as[0].ID
			if len(as) > 1 {
				id = fmt.Sprintf("%s and %d more", id, len(as)-1)
			}
			err = PanicRecovered.With(id, p)
		}
	}()
	o := isieve.Options{Learned: s.learned}
	if c := s.o.Classifier; c != nil {
		o.Classify = func(headings, texts []string) ([][]string, error) {
			return c.Rank(ctx, headings, texts)
		}
	}
	ids := make([]string, len(as))
	ss := make([]isieve.Sectioned, len(as))
	for i, a := range as {
		ad := ads.Ad{ID: a.ID, Title: a.Title, HTML: a.HTML}
		if len(a.Locations) > 0 {
			ad.Location = &a.Locations[0]
		}
		if len(a.Locations) > 1 {
			ad.LocationCanonical = &a.Locations[1]
		}
		ids[i] = a.ID
		ss[i] = isieve.Sectioned{Title: a.Title, Sections: chunk.SectionsOf(ad)}
	}
	return o.ManyAds(ids, ss)
}

func failed(id string, st Status, d *Diagnostic) AdResult {
	return AdResult{ID: id, Status: st, Code: d.Code.String(), Message: d.Message}
}

// result is an ad's result, with the artefacts wanted.
func result(ca chunk.Ad, want []Artefact) AdResult {
	r := AdResult{ID: ca.ID, Status: OK}
	for _, w := range want {
		switch w {
		case Text:
			ps := make([]string, 0, len(ca.Normalised))
			for _, p := range ca.Normalised {
				ps = append(ps, p.Text)
			}
			r.Text = strings.Join(ps, "\n\n")
		case Chunks:
			r.Tokens, r.Embedded, r.Unmapped = ca.Tokens, ca.Embedded, ca.Unclassified
			for _, c := range ca.Chunks {
				pc := Chunk{Kind: string(c.Kind), Heading: c.Heading, PlacedBy: c.PlacedBy, Use: Use(c.Use),
					Text: c.Text, Unmapped: c.Unmapped, Tokens: c.Tokens}
				for _, f := range c.Fields {
					pc.Fields = append(pc.Fields, Field{Label: f.Label, Value: f.Value})
				}
				for _, f := range c.Facts {
					pc.Facts = append(pc.Facts, Fact{Kind: f.Kind, Text: f.Text, Values: f.Values})
				}
				r.Chunks = append(r.Chunks, pc)
			}
		case Facts:
			for _, c := range ca.Chunks {
				for _, f := range c.Facts {
					r.Facts = append(r.Facts, Fact{Kind: f.Kind, Text: f.Text, Values: f.Values})
				}
			}
		}
	}
	return r
}
