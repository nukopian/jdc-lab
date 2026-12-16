package sieve

import (
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// A Cache keeps values by key, for a sieve to look up before it works
// out what it has worked out before (2026-0116). Values are bytes, so
// that any store fits behind it, in memory, as MemoryCache is, or a
// durable one, such as Redis, without knowing the sieve's types.
//
// Get gives a key's value and true, or false if it has none. A store
// that fails gives its error: the sieve logs it, SIV810W, and works as
// it would on a miss, so a cache never fails a request. A Cache must be
// safe for use by several goroutines at once.
type Cache interface {
	Get(ctx context.Context, key string) (value []byte, ok bool, err error)
	Set(ctx context.Context, key string, value []byte) error
}

// The keys' prefixes name what each holds and the format of its value,
// so that a change to either never reads an old value as a new one.
const (
	prefixVerdict = "sieve/verdict/v1/"
	prefixAd      = "sieve/ad/v1/"
	prefixVector  = "sieve/vector/v1/"
)

// key is a prefix and a hash of the parts, each ended by a zero byte,
// so that parts can't run into each other.
func key(prefix string, parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return prefix + hex.EncodeToString(h.Sum(nil))
}

// verdictKey is the key of the classifier's verdict on a line: what it
// ranks depends only on its model, the platform it runs on, the line's
// heading and its text. The same quantised model can rank differently
// on another CPU, so a verdict from one platform is never another's.
func verdictKey(classifier, platform, heading, text string) string {
	return key(prefixVerdict, classifier, platform, heading, text)
}

// adKey is the key of an ad's result: the same ad, by its title, HTML
// and locations, and the same version stamp always give the same
// answer. The ad's id isn't in it: two ads with the same content share
// a result, given back under each one's own id.
func adKey(version string, a Ad) string {
	parts := []string{version, a.Title, a.HTML}
	return key(prefixAd, append(parts, a.Locations...)...)
}

// VectorKey is the key of a text's vector, as 2026-0061's D6 has it:
// the text embedded, with the embedder's model and the vector's
// dimensions, so that ads that sieve to the same text share a vector,
// and a release of the rules re-embeds only the ads whose text changed.
// The sieve has no embedder yet; this is for the one that comes.
func VectorKey(model string, dimensions int, text string) string {
	return key(prefixVector, model, strconv.Itoa(dimensions), text)
}

// A MemoryCache is a Cache in memory, bounded in bytes: past its
// bound, it drops what was used least recently. Its zero value isn't
// usable; NewMemoryCache makes one.
type MemoryCache struct {
	mu    sync.Mutex
	max   int64
	size  int64
	order *list.List // most recently used first
	items map[string]*list.Element
}

type entry struct {
	key   string
	value []byte
}

// entryOverhead is a rough count of what an entry costs beyond its key
// and value: the map's slot, the list's element and the entry itself.
const entryOverhead = 128

func (e *entry) size() int64 { return int64(len(e.key) + len(e.value) + entryOverhead) }

// NewMemoryCache gives a cache holding at most maxBytes, counting keys,
// values and a little for each entry's keeping.
func NewMemoryCache(maxBytes int64) *MemoryCache {
	return &MemoryCache{max: maxBytes, order: list.New(), items: map[string]*list.Element{}}
}

// Get gives a key's value, if the cache has it. It never fails. The
// value is the cache's own, not a copy: don't change it.
func (c *MemoryCache) Get(_ context.Context, key string) ([]byte, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		return nil, false, nil
	}
	c.order.MoveToFront(el)
	return el.Value.(*entry).value, true, nil
}

// Set keeps a key's value, dropping the least recently used to make
// room. A value bigger than the whole cache isn't kept. It never fails.
// It keeps value itself, not a copy: don't change it after.
func (c *MemoryCache) Set(_ context.Context, key string, value []byte) error {
	e := &entry{key: key, value: value}
	if e.size() > c.max {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		c.size -= el.Value.(*entry).size()
		c.order.Remove(el)
	}
	c.items[key] = c.order.PushFront(e)
	c.size += e.size()
	for c.size > c.max {
		last := c.order.Back()
		old := last.Value.(*entry)
		c.order.Remove(last)
		delete(c.items, old.key)
		c.size -= old.size()
	}
	return nil
}

// Len is how many entries the cache holds.
func (c *MemoryCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

// Size is the bytes the cache's entries take, as it counts them.
func (c *MemoryCache) Size() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.size
}

// The cache's kinds, as its metric names them.
var (
	kindVerdict = attribute.String("kind", "verdict")
	kindAd      = attribute.String("kind", "ad")
)

// lookup gets a key's value from the cache, counting it, and logging a
// store's failure; a failure is a miss.
func (s *Sieve) lookup(ctx context.Context, kind attribute.KeyValue, key string) ([]byte, bool) {
	v, ok, err := s.o.Cache.Get(ctx, key)
	if err != nil {
		s.cacheFailed(ctx, "get", err)
		ok = false
	}
	s.lookups.Add(ctx, 1, metric.WithAttributes(kind, attribute.Bool("hit", ok)))
	return v, ok
}

// keep sets a key's value in the cache, logging a store's failure.
func (s *Sieve) keep(ctx context.Context, key string, value []byte) {
	if err := s.o.Cache.Set(ctx, key, value); err != nil {
		s.cacheFailed(ctx, "set", err)
	}
}

// cacheFailed logs a store's failure, SIV810W, at most once every ten
// seconds, so that a store gone doesn't flood the log with a line for
// each lookup. A failure because the request's context is done isn't
// the store's, and isn't logged.
func (s *Sieve) cacheFailed(ctx context.Context, op string, err error) {
	if ctx.Err() != nil {
		return
	}
	now := time.Now().Unix()
	last := s.warned.Load()
	if now-last < 10 || !s.warned.CompareAndSwap(last, now) {
		return
	}
	d := CacheFailed.Wrap(err, op, err)
	s.o.Logger.Warn(d.Message, "code", d.Code.String())
}

// rank asks the classifier about the lines whose verdicts the cache
// hasn't, and the cache about the rest, keeping the classifier's new
// verdicts.
func (s *Sieve) rank(ctx context.Context, headings, texts []string) ([][]string, error) {
	c := s.o.Classifier
	if s.o.Cache == nil {
		return c.Rank(ctx, headings, texts)
	}
	out := make([][]string, len(texts))
	keys := make([]string, len(texts))
	var mh, mt []string
	var at []int
	for i := range texts {
		keys[i] = verdictKey(c.ID(), s.platform, headings[i], texts[i])
		if v, ok := s.lookup(ctx, kindVerdict, keys[i]); ok {
			out[i] = strings.Split(string(v), "\n")
			continue
		}
		mh, mt, at = append(mh, headings[i]), append(mt, texts[i]), append(at, i)
	}
	if len(mt) == 0 {
		return out, nil
	}
	ranked, err := c.Rank(ctx, mh, mt)
	if err != nil {
		return nil, err
	}
	// An answer for the wrong number of lines can't be matched to them,
	// and isn't kept; nor is a line ranked with fewer than the two
	// kinds the sieve reads. Either fails the request, as without a
	// cache.
	if len(ranked) != len(mt) {
		return nil, fmt.Errorf("sieve: the classifier ranked %d lines of %d", len(ranked), len(mt))
	}
	for j, kinds := range ranked {
		out[at[j]] = kinds
		if len(kinds) >= 2 {
			s.keep(ctx, keys[at[j]], []byte(strings.Join(kinds, "\n")))
		}
	}
	return out, nil
}

// cachedAd gives an ad's result from the cache, under the ad's own id,
// if the cache has it.
func (s *Sieve) cachedAd(ctx context.Context, a Ad) (AdResult, bool) {
	if s.o.Cache == nil {
		return AdResult{}, false
	}
	v, ok := s.lookup(ctx, kindAd, adKey(s.version, a))
	if !ok {
		return AdResult{}, false
	}
	var r AdResult
	if err := json.Unmarshal(v, &r); err != nil {
		s.cacheFailed(ctx, "get", err)
		return AdResult{}, false
	}
	r.ID = a.ID
	return r, true
}

// cacheAd keeps an ad's result, if it is one the same ad would always
// get: placed, or unparseable. A failure of the classifier, or an ad
// not reached, could go otherwise next time.
func (s *Sieve) cacheAd(ctx context.Context, a Ad, r AdResult) {
	if s.o.Cache == nil || !(r.Status == OK || r.Code == Unparseable.String()) {
		return
	}
	v, err := json.Marshal(r)
	if err != nil {
		s.cacheFailed(ctx, "set", err)
		return
	}
	s.keep(ctx, adKey(s.version, a), v)
}

// only is an ad's result with only the artefacts wanted.
func only(r AdResult, want []Artefact) AdResult {
	if !slices.Contains(want, Text) {
		r.Text = ""
	}
	if !slices.Contains(want, Chunks) {
		r.Chunks, r.Totals = nil, nil
	}
	if !slices.Contains(want, Facts) {
		r.Facts = nil
	}
	return r
}
