# TODO

## Bump grammar to v0.6.1

**From:** grammar's session, 2026-12-13 (grammar cf6805801e744b7048778b7bbe24ed1ae94e649c)
**Waiting on:** nothing; not urgent, so do it in the next release's wash-up

**What:** `go.mod` asks for grammar v0.5.6; v0.6.1 is out. Move to it.

**Why:** to keep `GOWORK=off` builds, CI and anyone cloning the lab on
the grammar the lab already runs locally: `go.work` joins `../grammar`,
whose `develop` is v0.6.1, so local runs use it already. Nothing in the
lab needs v0.6.1, which is why this can wait.

**What's known:** v0.6.0 has one breaking change: a rule, proto, grammar
or role must end its line, or be followed by `;` or `}`, as in Raku, so
`token a { x } token b { y }` on one line is now a compile error. A `#`
inside a character class is now the character, not a comment. The lab's
tests and `go vet` passed against grammar's checkout on 2026-12-13, so
neither should touch it. The rest is grammar's how-to guide, and v0.6.1
changed only the guide. It needs scalar v0.6.5, which the lab already
asks for.

**When:** in the next release's wash-up (MAINTAINING's step 0), after
`pipeline run claude/before` saves the run, so `pipeline compare` shows
the bump moved nothing. Sooner only if a session needs something new in
grammar.

**Steps:**

```
cd ~/Git/github.com/nukopian/jdc-lab
GOWORK=off go get github.com/nukopian/grammar@v0.6.1
GOWORK=off go mod tidy
GOWORK=off go vet ./...
GOWORK=off go test ./...
```

Then run the pipeline and compare it with `claude/before`, and add a
line to the CHANGELOG's Unreleased.

**Done when** `go.mod` names grammar v0.6.1 (or later), the tests pass
with `GOWORK=off`, and `pipeline compare` shows nothing moved.
