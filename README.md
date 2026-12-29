# JDC Lab

**Exploring better representations of job descriptions for search**

A lab for one question: how can search over job descriptions get
better, while spending less on embeddings?

A whole job description makes a poor single embedding. One vector has
to stand for everything in the advert at once: the role, the
requirements, the salary, the benefits, the company blurb and the legal
boilerplate.

## Why it's public

This is a learning lab as much as a research one. I'm using it to learn
Go, to get hands-on with embedding models and ONNX, and to work out how
search over text like this should be built, in the open, where anyone
can follow along and reuse what's useful.

So its code, its method and its findings are public; its data isn't.
The job ads it reads were written by the employers who placed them, and
aren't ours to publish, so the ads, and the detailed results drawn from
them, are kept privately. What's here is the code to run, how it works
([docs/PIPELINE.md](docs/PIPELINE.md)), and figures summed over many
ads, never an ad itself.

## The idea

Not all of a job description deserves an embedding. The lab tests a
pipeline that finds the advert's structure first, then gives each part
the representation that suits it:

- **Metadata** for facts with a definite value, such as salary,
  location, contract type and working pattern.
- **Taxonomy links** for skills and occupations.
- **Embeddings** only for the prose that carries meaning for search:
  the summary, the role, the responsibilities and the requirements.

The rule throughout is to use the cheapest technique that is accurate
enough. Rules and grammars come first, then taxonomies, then
embeddings, and a large language model only where those fall short.

## Where it stands

- **A pipeline, by rules alone.** It splits each ad into the blocks a
  reader sees, as its author laid them out, by newlines as well as
  tags, splits walls of text into sentences, finds its headings and
  fields, by bold, italic and heading tags, and those run into walls
  too, or in plain text by how a line stands, divides it into sections (summary, role, responsibilities,
  requirements, benefits and the rest), and finds the boilerplate that ads repeat whatever the job. Grammars read
  the facts ads state, pay, base or on target, hours, work pattern,
  remote or hybrid, schedule and postcode, and the checks a job
  requires, such as DBS or the right to work, as values, leaving out
  sums that aren't the job's pay: a bonus, an allowance, a golden hello,
  a project's value. Its chunks are what an embedding job would ask for: the
  ad's title on its own, one chunk for each kind of section, the
  requirements with their essential and desirable as sub-lists, and the
  details listing every field and fact the ad states, wherever it
  states them. A sieve places each line: it takes out first what's
  surely the job's, its facts, the header atop the ad and the lines
  under known headings, reads the rest in order, and finds the right to
  work, safeguarding and the recruiter's notices by what they say, and
  a small classifier, run from Go, places what's left. `shape` shows any ad at each stage, from its HTML to its
  chunks, to see where its shape changes; `chunk` shows any ad's
  chunks, saying what to embed, what becomes metadata, and what placed
  each, as text, data, or web pages of ads before and after, each ad as
  written or as the normalised job description its chunks make, for any
  number of ads, every ad of the samples in about 4 minutes, or about
  42 s without the classifier; and each
  run shows 20 ads in their chunks, the same in every run, to read by
  eye. `chunkd` serves the chunks on this machine: a page to find
  any ad, or paste one, and see it beside its chunks, and a JSON API
  for the same, built on the sieve as a Go library, `pkg/sieve`, which
  another module can import. `sieved` is the service another system
  calls: a batch of ads in, each ad's text, chunks or facts out, with
  load shed, deadlines, coded errors and OpenTelemetry, and a page to
  try it, in an image for amd64 and arm64, and a demo that runs it with
  one command. It caches what it has worked out, and an ad takes it
  about 6 ms with the classifier, nearly all of it work, not HTTP;
  batches of 50 go a third faster, 115 ads a second, and a cache 13%
  faster again over a whole run. [docs/PIPELINE.md](docs/PIPELINE.md) says how each stage works,
  what it measured, and how to improve it. The sieve has since moved, with
  everything it was built from, into a private repository of its own,
  to be worked on and deployed there; the lab keeps its own copy, and
  changes no longer pass between the two.
- **Measured on two samples** of 2,000 and 5,000 ads, from different
  kinds of job, and checked on a third of 21,000. 88% of ads have
  headings, and about four in five heading uses are recognised by
  rule, on all three, and on a fourth sample of 1,597, by the same
  rules, unchanged. About a fifth of an ad is boilerplate, found
  even with a few words changed, or application and legal text, that
  probably needn't be embedded: a first answer to whether search can
  improve while embedding less. A third of ads state a working
  pattern, such as "Monday to Friday, 9am–5pm": a fact for metadata,
  not embedding. Chunked, an ad's embedded text is 81.3% of its tokens,
  its title and benefits included: the rest is facts, and boilerplate,
  applying, legal text and the employer's account of itself among it;
  the lines the classifier places, which the rules alone left out, add
  about 6 points. The lines the rules are
  unsure of, about one in eight, they place rightly about half the
  time, 54% on 214 judged by hand, and so does a word-count classifier,
  53%: the bar a small classifier has to clear. A small language model
  run locally, Qwen3.5 4B, places 73% of them rightly, and its labels
  for four kinds, the summary, the role, the responsibilities and the
  requirements, are right often enough, checked by hand, for a
  classifier to learn from. Trained on 19,305 of those labels and the
  rules' confident lines, a small classifier, bge-small, places 65%,
  all of its gain on text under no known heading. In six kinds, with
  the responsibilities in the role and the desirable in the
  requirements, the sieve with it places 80%, against the rules' 59%.
  A model half as deep, MiniLM-L6, has taken its place: it places 76%,
  but where the two differ on whether a line is embedded, it's right
  about as often, judged blind, and it's 1.76 times faster. The
  headings the classifier's labels place one way, reviewed by hand,
  are rules of the sieve's own, correcting 1,664 of its lines. The
  rules' figures here are the chunker's, the sieve's forerunner, which
  was retired once the sieve had replaced it, with the programs that
  scored it.
  It runs from Go, its tokenizer matching Python's token for token,
  with no language model and no Python at run time: a few milliseconds
  an ad. Judged blind on random samples, about one line in ten is on
  the wrong side of what's embedded (10.9%, 5.5% to 16.4% at 95%): 10%
  of the embedded lines shouldn't be, and 19% of those left out are the
  job's; 5% of the facts listed are wrong. Measured again at v0.13.0,
  on a fresh draw, 13.5% (7.4% to 19.5%): no measurable change.
- **Next:** the proof of concept is finished. The
  [roadmap](docs/changes/ROADMAP.md) holds ideas, none yet chosen.
- **Retrieval** has had a first test: with job titles as queries, an
  ad without its boilerplate is found as well as the whole ad, for 16%
  fewer tokens, and the summary alone nearly as well, for a quarter of
  them. Titles are a narrow test, and boilerplate's verdict, checked on
  a judged sample, takes too much: about a third of the boilerplate
  text left out of the embeddings isn't boilerplate alone, but a large
  employer's own account of the role, the setting, or requirements in
  an agency's notices. An employer's account of the role, and job
  lines, are now kept: 4% of what the verdict took out of search
  comes back. So nothing is dropped yet. A second
  test asked for a title with a place or a work pattern, with the facts
  the chunker then read: filtering on the fact found what was asked for
  far better than embedding it
  (precision at 10 of 0.66 against 0.31 for a place, 0.59 against 0.39
  for a work pattern, judged), where the fact is read right. Run again
  on the sieve's facts, it holds: 0.65 against 0.33 for a place, 0.63
  against 0.37 for a work pattern, contract read far better; but the
  sieve read remote line by line, without the chunker's weighing of
  the whole ad, right only 3 times in 17; it weighs the whole ad again
  now, and lists the checks a job requires, which it had left out.
- **Embeddings** have had a first look: two small local models,
  `BAAI/bge-base-en-v1.5` and `intfloat/e5-small-v2`, compared at
  matching section headings to section types. BGE separated the types
  more clearly, but the test was too small to settle anything, and it
  has to be rerun fairly for E5. ONNX Runtime works from both Python and
  Go, so a model chosen in Python can also run from Go. A third,
  `BAAI/bge-small-en-v1.5`, suggests a kind for each unknown heading
  from the known headings nearest it, phrases to add to the rules:
  about four in five of its confident suggestions are right, but names
  of advertisers and slogans get a kind too.

## Layout

Go does most of the work. Python is used where its machine-learning
tools are needed: evaluating models, exporting them to ONNX, and
notebooks. Perl is optional: a handy tool for working through
text along the way, able to call the lab's Python. Nothing in the lab
depends on it.

Each language has its own place, with programs and reusable code kept
apart. Everything in the repository, folder by folder:

| Path | What's there |
|------|--------------|
| `python/bin/`, `python/lib/` | Python programs, and the lab's Python package, `jdclab` |
| `python/notebooks/`, `python/tests/` | Jupyter notebooks for exploration, and tests |
| `python/pyproject.toml` | Settings for pytest and ruff |
| `cmd/`, `internal/` | Go programs and packages |
| `pkg/` | Go packages other modules may import: the sieve as a library (roadmap 2026-0113), with its cache (2026-0116), and its HTTP handler, which `cmd/sieved` serves (2026-0114) |
| `perl/bin/`, `perl/lib/`, `perl/t/` | Optional Perl programs, the lab's Perl modules, and their tests |
| `docs/` | [PIPELINE.md](docs/PIPELINE.md), [KINDS.md](docs/KINDS.md), what each kind of line is, [DIAGNOSTICS.md](docs/DIAGNOSTICS.md), the sieve's message codes, [SETUP.md](docs/SETUP.md) and [MAINTAINING.md](docs/MAINTAINING.md), and the PDFs' style sheet |
| `docs/changes/` | A [record](docs/changes/README.md) of each planned change: the plan, and what happened |
| `scripts/` | Scripts for the repository itself: running every language's tests, and building the PDFs |
| `.github/workflows/` | CI on every push: the Go checks and tests, the image built and started on amd64 and arm64, and the secret scan |

And file by file, at the root:

| File | What it's for |
|------|---------------|
| `requirements.txt` | Python packages, every one pinned |
| `.python-version` | The Python version, for pyenv |
| `go.mod`, `go.sum` | The Go module and its dependencies |
| `Dockerfile`, `.dockerignore` | The image of `sieved`, the service, and what goes into building it |
| `compose.yaml` | The demo: `sieved` with the classifier and the page to try it |
| `cpanfile` | Perl modules, with the tools for working on the code |
| `.perltidyrc`, `.perlcriticrc` | Perl::Tidy's and Perl::Critic's profiles |
| `.envrc` | Sets up Python, Perl and Go on entering the folder, with direnv |
| `.gitignore` | What stays out of git, by language |
| `CHANGELOG.md` | What changed in each release |
| `docs/changes/ROADMAP.md` | What the lab means to do, and why |

Kept out of git: `data/` (job descriptions), `models/` (models and ONNX
exports), `bin/` (Go programs once built), and `.venv/`. gitleaks scans
the whole history for secrets on every push, and GitHub's secret
scanning and push protection are on as well.

## Running it

The lab needs Python 3.12, Go 1.26 and ONNX Runtime, and optionally
Perl 5.36. [SETUP.md](docs/SETUP.md) sets everything up from nothing,
step by step, and [MAINTAINING.md](docs/MAINTAINING.md) covers working
on the lab: tests, style, dependencies and the checks before
committing. [PIPELINE.md](docs/PIPELINE.md) describes how the lab
turns a job ad into blocks, headings, sections and boilerplate, what
each stage decides, and what it has measured so far. To try the
sieve on any ad, `go run ./cmd/chunkd` and open
<http://127.0.0.1:8060/>; to try the service, `go run ./cmd/sieved -try`,
or `docker compose up` for the demo in its image, and open
<http://127.0.0.1:8080/>.
