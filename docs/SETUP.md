# Setting up JDC Lab

How to set the lab up from nothing on a Mac: every tool, where it comes
from, and how to check it works. Other systems need the same tools, from
their own package managers. [MAINTAINING.md](MAINTAINING.md) covers
working on the lab once it's set up.

Keep this guide in step with the lab. When a tool, version or setup
step changes, the change and the guide go in the same commit.

## Tools

| Tool | Version | For | Install on macOS |
|------|---------|-----|------------------|
| Homebrew | any | installing the rest | [brew.sh](https://brew.sh) |
| git, gh | any recent | the repository; gh for GitHub | `brew install gh` |
| direnv | any recent | sets up the environment on `cd` | `brew install direnv` |
| pyenv | any recent | the Python version | `brew install pyenv` |
| Python | 3.12.12 | experiments, ONNX export | see [Python](#python) |
| ONNX Runtime | 1.31.0 | running ONNX models from Go | `brew install onnxruntime` |
| gvm | any recent | Go versions, side by side | see [Go](#go) |
| Go | 1.26.12 or newer | running models | `gvm install go1.26.12 -B` |
| perlbrew | any recent | optional: Perl versions and module libraries | see [Perl](#perl) |
| Perl | 5.36.3 | optional: working through text | see [Perl](#perl) |
| gitleaks | 8.30.1 | scanning history for secrets | `brew install gitleaks` |
| pandoc, Prince | any recent | PDFs of the documents | `brew install pandoc` and `brew install --cask prince` |
| watchexec | 2.8.0 or newer | optional: restarting `chunkd` when the code or the run changes | `brew install watchexec` |
| Colima, Docker | Docker 29 or newer, with Compose and Buildx | optional: the image and the demo | see [The image and the demo](#the-image-and-the-demo) |

## Get the code

```
git clone git@github.com:nukopian/jdc-lab.git
cd jdc-lab
```

That checks out `main`, the latest release. Work happens on `develop`:
to work on the lab, `git switch develop` (see
[MAINTAINING.md](MAINTAINING.md#branches)).

The Go side can use two sibling projects,
[grammar](https://github.com/nukopian/grammar) and
[scalar](https://github.com/nukopian/scalar). Clone them beside the lab
if you want to work on them at the same time, so the three share a
parent folder:

```
git clone git@github.com:nukopian/grammar.git ../grammar
git clone git@github.com:nukopian/scalar.git ../scalar
```

Commits are signed. To sign with an SSH key, in the lab's folder, using
the public half of whichever key GitHub has as your signing key:

```
git config gpg.format ssh
git config user.signingkey ~/.ssh/id_ed25519.pub
git config commit.gpgsign true
```

## direnv

The lab's [`.envrc`](../.envrc) sets up its environment whenever you
enter the folder:

- **Python:** it activates the venv, and puts `python/lib` on
  `PYTHONPATH`.
- **Perl:** it switches to `perl-5.36.3@jdc-lab`, puts `perl/lib` ahead
  of that library on `PERL5LIB`, and adds the venv's packages to
  `PYTHONPATH`, after `python/lib`, so that Inline::Python sees them.
- **Go:** it puts gvm's Go at the version in `go.mod` first on the
  `PATH`, whatever `gvm use` says elsewhere. Raising the version in
  `go.mod` moves the lab with it, once gvm has that version installed.
  It also points `GOBIN` at `bin/`, for `go install`.
- **`bin/` and `scripts/`:** it puts both on the `PATH`, ahead of the
  system's folders, so the lab's programs and the repository's scripts
  run by name. `bin/` is added even before the first `go install`
  creates it, so it needs no reload afterwards.
- **`.env`:** it reads it, if there is one.

It skips any of the three languages, with a note, when its setup isn't
there yet, so it's safe to allow before the steps below. Without gvm,
the lab uses whichever `go` is on the `PATH`. Any Go from 1.21 on will
then download the version `go.mod` asks for.

Watch for other tools that rebuild the `PATH` at every prompt or change
of folder, such as `mise activate`. Their hooks can run after direnv's
and undo it, moving the lab's folders behind the system's. Then, in the
lab, `perl` turns out to be macOS's own, or `python3`, `pytest`, `ruff`
and `ty` Homebrew's, while the lab's are still there further down. This
lists the hooks in the order they run; direnv's, `_direnv_hook`, should
be the last that changes the `PATH`:

```
echo $chpwd_functions $precmd_functions
```

Either don't load such a tool, or use a mode that leaves the `PATH`
alone, such as mise's shims (`mise activate zsh --shims`).
`test-all.sh` puts the lab's tools first for itself, so it isn't fooled
either way.

Hook direnv into the shell once, by adding this line to `~/.zshrc`:

```
eval "$(direnv hook zsh)"
```

direnv only runs an `.envrc` you've allowed. Allow the lab's after
cloning, and again whenever it changes:

```
direnv allow
```

Values that are yours alone, such as tokens, go in `.env`. It's
git-ignored, and holds lines of the form `NAME=value`. direnv reads it
as data, without running it as shell code, and watches it: creating or
editing `.env` reloads the environment at the next prompt, with no
`direnv allow` needed.

`.envrc` is bash, with direnv's standard library loaded first.
`log_status`, `path_add`, `PATH_add` and `dotenv_if_exists` come from
there. `man direnv-stdlib` documents the library, and `direnv stdlib`
prints its source.

## Python

`.python-version` names the Python, and pyenv picks it up in the lab's
folder. `requirements.txt` pins every package, including indirect ones,
for that version, the lab's tools (pytest, ruff, ty) included.

Build Python with `--enable-shared`, which pyenv doesn't do by default.
Only the optional Perl side needs it, because Inline::Python links
against Python's shared library. It does no harm otherwise, and saves
rebuilding Python if you want Perl later.

```
PYTHON_CONFIGURE_OPTS=--enable-shared pyenv install --skip-existing "$(cat .python-version)"
"$(pyenv prefix)/bin/python" -m venv .venv
.venv/bin/pip install -r requirements.txt
.venv/bin/pip check
```

If that Python was already installed, check how it was built: this
prints `1` for a shared build. Otherwise, reinstall it with `--force`
added to `pyenv install`, and rebuild the venv.

```
"$(pyenv prefix)/bin/python" -c 'import sysconfig; print(sysconfig.get_config_var("Py_ENABLE_SHARED"))'
```

The embedding models come from Hugging Face. They're downloaded on
first use into Hugging Face's cache (`~/.cache/huggingface`), not into
the lab.

`mlx-lm` runs language models on Apple silicon's GPU, quantised, so a
model too large for memory at full size fits. It and `mlx` install
only on an Apple-silicon Mac: elsewhere `pip` skips them, and what
needs them won't run. To check:

```
.venv/bin/python -c 'import mlx.core as mx; print(mx.metal.is_available())'
```

## ONNX Runtime

Two copies, one for each language:

- **Python** uses the `onnxruntime` package in the venv, installed
  above.
- **Go** uses the shared library from Homebrew,
  `/opt/homebrew/lib/libonnxruntime.dylib`, through
  [`github.com/yalue/onnxruntime_go`](https://github.com/yalue/onnxruntime_go).

```
brew install onnxruntime
brew pin onnxruntime
```

Keep them on the same version, so that a model gives the same answers
from both languages. `requirements.txt` pins Python's; `brew pin` holds
Homebrew's, so `brew upgrade` leaves it alone until both are moved
together ([MAINTAINING.md](MAINTAINING.md#onnx-runtime) has how).
`brew list --pinned` shows what's held. To compare the two:

```
.venv/bin/python -c 'import onnxruntime; print(onnxruntime.__version__)'
brew list --versions onnxruntime
```

### The classifier, for Go

Go runs the six-kind classifier (`internal/classifier`) from an ONNX
export of the model `train_classifier.py` trained, with its vocabulary
and labels beside it. The sieve, which places an ad's lines by default,
asks it of the lines its rules leave, so `chunk`, `chunkd`, `view`,
`shape`, `lines`, `retrieval-set` and `pipeline run` need it, and stop,
saying so, without it; `-classify=false` runs them without it, the
leftover lines' kinds then less often right. The sieve also reads the headings it has learned
from the classifier's labels, `data/learned/headings.txt`, from the
private data store; without it, it says so and places without them.
The model, MiniLM-L6 since roadmap 2026-0086, is trained, in six
kinds, from the training set in the private data store (about half an
hour on an M2), then exported:

```
python python/bin/train_classifier.py --kinds 6 sentence-transformers/all-MiniLM-L6-v2 data/training/2026-0040/train.jsonl models/classifier-minilm-l6-six --test data/judgements/2026-0040-test-lines.jsonl
```

Once the model is in `models/classifier-minilm-l6-six`, export it:

```
python python/bin/export_classifier.py models/classifier-minilm-l6-six
```

It writes `model.onnx`, `vocab.txt` and `labels.txt` there, and stops if
ONNX Runtime's logits differ from PyTorch's by more than 1e-4. The Go
tests that need them skip, saying so, until they're there. To check Go
against Python on the judged test lines, as `internal/classifier`'s
tests do, write Python's logits for them too:

```
python python/bin/export_classifier.py models/classifier-minilm-l6-six --pairs data/judgements/2026-0040-test-lines.jsonl models/classifier-minilm-l6-six/test-check.jsonl --logits
```

The sieve as a library (`pkg/sieve/onnx`) loads the classifier only
once its files match a manifest of their checksums, which names the
model in every answer's version stamp. Write it after each export:

```
cd models/classifier-minilm-l6-six && shasum -a 256 model.onnx vocab.txt labels.txt > SHA256SUMS; cd -
```

A program built on the library finds the classifier's folder at
`$SIEVE_CLASSIFIER` and the learned headings at `$SIEVE_LEARNED`; with
neither set, it places lines by rules alone. `$SIEVE_THREADS` sets how
many threads the classifier runs on: unset, it takes one a core.
`$SIEVE_PLACES` names a file of places, a name a line, which `chunk
-places` writes from a run's ads:

```
go run ./cmd/chunk -places > data/runs/latest/places.txt
```

`sieved`, the service, takes the same settings as flags or as those
variables, and serves on 127.0.0.1:8080:

```
go run ./cmd/sieved -classifier models/classifier-minilm-l6-six -learned data/learned/headings.txt -places data/runs/latest/places.txt -try
```

`-try` serves a page at <http://127.0.0.1:8080/> to paste an ad into;
`go run ./cmd/sieved -help` lists the rest. It sends traces and metrics
only when an `OTEL_EXPORTER_OTLP_ENDPOINT` is set. `-grace` keeps it
taking work for a while after a signal to stop, while `/v1/ready`
answers 503, so that a load balancer can stop sending first; it's off
unless set. It keeps the classifier's verdicts and ads' results in
memory, up to `-cache-size` MiB, 256 by default, 0 for none; the
answers are the same either way. With a cache, it limits Go's heap
softly to the cache's size and 128 MiB more, unless `GOMEMLIMIT` sets a
limit of its own: without one, Go lets the heap grow to about twice what
it holds. The classifier's memory, about 200 MiB, is ONNX Runtime's and
outside the limit.

`sieve-figures` takes the figures a deployment is sized by, with the
conditions they were taken in: how long ads take, one at a time or in
batches, the CPU an ad costs, the memory held, and with `-repeats`,
how often the work repeats. Build it against the published grammar and
scalar, as the image is, and take the figures with nothing else
running; it gives the load as it started:

```
GOWORK=off go run ./cmd/sieve-figures -classifier models/classifier-minilm-l6-six -learned data/learned/headings.txt -places data/runs/latest/places.txt -n 500
```

`-batch` sets the ads a request, `-cache` a cache's MiB, and `-url`
times a running `sieved` instead; `-help` lists the rest. `sieved`
keeps a cache of 256 MiB unless told otherwise, which the untimed
first pass fills, so to time its work rather than its cache, start it
with `-cache-size 0`, or give `sieve-figures` `-warm=false`.

With `-url`, the CPU and memory are `sieved`'s, not the command's: run
it under `/usr/bin/time -l` (`-v` on Linux), time a whole run through
it, then stop `sieved` itself, not `time`, which gives its maximum
resident set size as it exits. PIPELINE.md's figures for `sieved`'s
memory were taken so:

```
GOWORK=off go build -o /tmp/sieved ./cmd/sieved
GOWORK=off go build -o /tmp/sieve-figures ./cmd/sieve-figures
/usr/bin/time -l /tmp/sieved -listen 127.0.0.1:18080 -classifier models/classifier-minilm-l6-six -learned data/learned/headings.txt -places data/runs/latest/places.txt &
until curl -sf http://127.0.0.1:18080/v1/ready; do sleep 1; done
/tmp/sieve-figures -url http://127.0.0.1:18080 -batch 50 -warm=false
pkill -TERM -x sieved
```

### The image and the demo

`sieved` also comes as an image, for amd64 and arm64, with ONNX Runtime
built in. The demo runs it with the classifier, the learned headings
and the places mounted read-only, and the page to try it. On a Mac,
[Colima](https://github.com/abiosoft/colima) runs the containers, and
Homebrew's Docker client drives them:

```
brew install colima docker docker-compose docker-buildx
colima start
```

Homebrew's Compose and Buildx are plugins: tell the client where they
are, in `~/.docker/config.json`:

```json
{ "cliPluginsExtraDirs": ["/opt/homebrew/lib/docker/cli-plugins"] }
```

`docker compose version` and `docker buildx version` should each answer
with a version. With the classifier exported, the learned headings
copied from the private data store and the places written, as above,
the demo is one command, from the lab's folder:

```
docker compose up
```

The first time, it builds the image, which takes about five minutes.
Once the log says `SIV002I`, ready, open <http://127.0.0.1:8080/>.
Ctrl-C stops it. If something is elsewhere, `SIEVE_MODELS_DIR` names the models' folder,
`SIEVE_CLASSIFIER_NAME` the classifier's within it, `SIEVE_LEARNED_FILE`
and `SIEVE_PLACES_FILE` the others, and `SIEVE_PORT` another port, in
the environment or a `.env` file; `compose.yaml` has the rest.

The image alone runs by rules, with nothing mounted:

```
docker build -t jdc-lab/sieved:dev .
docker run --rm -p 127.0.0.1:8080:8080 jdc-lab/sieved:dev -try
```

Colima runs arm64 on an Apple silicon Mac. To build and run the amd64
image there too, under emulation, add `--platform linux/amd64` to each
command. It's about ten times slower, so a batch of many ads needs a
longer deadline, as `-deadline 60s -drain 60s`.

## Go

[gvm](https://github.com/moovweb/gvm) keeps several Go versions side by
side and switches between them, for the whole machine or for one
shell. That makes it easy to try the lab on another Go, or to build
grammar and scalar on the oldest Go they support. It needs the Xcode
Command Line Tools, which provide git, make, gcc and bison:

```
xcode-select --install
```

Install gvm with its installer script. It clones gvm into `~/.gvm` and
adds a line to `~/.zshrc` (or `~/.bashrc`) that loads gvm in each new
shell. Then load it into the current shell:

```
zsh < <(curl -sSL https://raw.githubusercontent.com/moovweb/gvm/master/binscripts/gvm-installer)
source ~/.gvm/scripts/gvm
```

Install the lab's Go and make it the default. `-B` installs Go's
published binary. Without `-B`, gvm builds Go from source, which needs
an older Go to build it.

```
gvm install go1.26.12 -B
gvm use go1.26.12 --default
go version
```

`gvm list` shows the installed versions. `gvm use go1.25.14` switches
the current shell only, and a new shell starts on the default again.

If you cloned grammar and scalar beside the lab, a workspace makes the
lab build against those clones rather than their published releases.
It's git-ignored, as it depends on where the clones are:

```
go work init . ../grammar ../scalar
```

## Perl

Perl is optional, and nothing else in the lab depends on it: skip this
section unless you want it. It's a handy tool for working through text
along the way, and through Inline::Python it can call the lab's Python,
ONNX Runtime included.

### perlbrew

[perlbrew](https://perlbrew.pl) keeps Perl versions apart from the
system's, and gives each project its own library of modules. Install
it, then load it in every new shell by adding the line it prints to
`~/.zshrc`. It's usually this one:

```
curl -L https://install.perlbrew.pl | bash
echo 'source ~/perl5/perlbrew/etc/bashrc' >> ~/.zshrc
source ~/perl5/perlbrew/etc/bashrc
```

Then install the lab's Perl, cpanm, and the lab's library. Building
Perl takes a couple of minutes. `--notest` skips Perl's own test suite,
and on macOS it's needed: with Xcode 27's tools the suite passes apart
from `porting/libperl.t`, a check of the build's symbol table that
trips over this toolchain's `nm`, and perlbrew stops at any failure.

```
perlbrew install perl-5.36.3 --notest
perlbrew install-cpanm
perlbrew lib create perl-5.36.3@jdc-lab
```

The lab's `.envrc` switches to `perl-5.36.3@jdc-lab` on entering the
folder, so run `direnv allow` again now: modules installed with `cpanm`
in the lab then go into the lab's library.

#### If Perl won't build on macOS

With Xcode 27.1 (Apple clang 21, building against the macOS 27.0 SDK),
`perlbrew install` fails for every Perl version: the build stops at
"Failed to build miniperl", because miniperl crashes with a
segmentation fault. Xcode 27.2 fixed it: Perl, the lab's modules and
their tests build with the defaults (checked 2026-12-08, on macOS
27.2.1). On Xcode 27.1, update Xcode, or build against an older SDK.
The Command Line Tools keep several, and `xcode-select --install`
installs them:

```
ls /Library/Developer/CommandLineTools/SDKs/
SDKROOT=/Library/Developer/CommandLineTools/SDKs/MacOSX26.5.sdk MACOSX_DEPLOYMENT_TARGET=26.0 perlbrew install perl-5.36.3 --notest
```

Use the newest SDK older than the one that fails: `xcrun --show-sdk-version`
shows which one the compiler is using. The variable is `SDKROOT`, with
no underscore: clang ignores `SDK_ROOT` and keeps its default SDK.
Modules installed with `cpanm` afterwards build without it.

### The modules

Then install the lab's Perl modules, listed in the
[`cpanfile`](../cpanfile), with the tools for working on the code. In
the lab's folder, with direnv on:

```
INLINE_PYTHON_EXECUTABLE="$PWD/.venv/bin/python3" cpanm --installdeps --with-develop .
```

That installs Inline::Python, DBIx::Squirrel (with DBI and
DBD::SQLite), Ekorn::Pipeline, the test toolchain (Test2::V0 and its
plugins) and the tools (`yath`, `perlcritic`, `perltidy` and
`scan-perl-prereqs`). Leave out `--with-develop` to skip the tools.
`INLINE_PYTHON_EXECUTABLE` builds Inline::Python against the venv's
Python: without it, Inline::Python asks which Python on the `PATH` to
use, and cpanm answers with the first it finds. The build links that
Python's shared library, so after changing the lab's Python, install
Inline::Python again:

```
INLINE_PYTHON_EXECUTABLE="$PWD/.venv/bin/python3" cpanm --reinstall Inline::Python
```

If cpanm stops on UUID's `t/3unique/v7_fork.t`, run the `--installdeps`
command again: that test is flaky, and passes on a second try.

## Check it works

Each language runs the same small demo: Python builds an ONNX model
that scores how alike some vectors are, saves it to
`models/onnx-demo.onnx`, and runs it; Go runs the same file; Perl, if
you set it up, runs it through Inline::Python. Run Python's first:

```
python python/bin/onnx_demo.py
go run ./cmd/onnx-demo
perl perl/bin/onnx-demo.pl
```

Each prints the ONNX Runtime version, then the same table, with `1.000`
along the diagonal. If the tables differ, the copies of ONNX Runtime
have drifted apart. The Go demo looks for the library in Homebrew's
place, unless `ONNXRUNTIME_LIB` names another.

Then run every language's tests at once. Each checks the same scores,
and a language that isn't set up is skipped with a note:

```
test-all.sh
```

It ends with a line per language, and `pass` for each one set up.

## Data

Job descriptions are not in the repository, and never go into it. Put
each export in `data/ingestion/`, which, like all of `data/`, is
git-ignored, named by its date, and convert it to the JSON Lines the
lab reads, named the same way. Each such file is a sample:

```
go run ./cmd/xml-to-jsonl data/ingestion/extract-20261024.xml data/ingestion/ads-20261024.jsonl
```

`data` can instead be a link to a private data store kept elsewhere,
with its exports in `ingestion/`, for those with access to one:
`ln -s /path/to/store data`. Git ignores the link as it does the
folder.

[PIPELINE.md](PIPELINE.md#running-it) has what to run after that.
