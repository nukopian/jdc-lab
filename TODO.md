# To do

## Take up grammar v0.14.0, then declare the grammars native

**From:** grammar's session, 2026-12-30 (grammar fa9656d5e50cb7b81a9ef5f730fbb2fa80bcd7ed),
and 2026-12-31 for v0.14.0 (grammar 8370014af2c07b1d63d4537a35d6d9a0dc9228a2)
**Waiting on:** nothing; grammar v0.14.0 is out

**What:** two things, in commits of their own: the version alone, and then
`Native()` on the lab's grammars, one at a time.

**Why:** a grammar declared native gives native matches from `Parse`, `Find`
and the rest, which take much less time to make than scalar data, and
`At` now reads them by the same paths. The version goes first, so that either
can be undone alone.

**What's known:** v0.12.0's code was rehearsed on 6f96f45, before the tag. The
whole output over 29,597 ads was the same as on v0.11.0, the lab's tests
passed, and no code had to change. Neither line of Upgrading was found to
apply: nothing keeps `To` or `ToAll` without calling it or gives it a bare
`nil`, and nothing calls `Get` or `All` with "~", "from", "to" or "made".

v0.13.0 changes how a lookbehind matches, `<?after …>` and `<!after …>`, and the order
of some alternations. Its code was rehearsed on 6503bb5, at grammar
e32f3c2351ee42b33b1a63114d211b0a5431c354, after which only its tests and documents
changed: the whole output over 29,597 ads was the same as on v0.12.0, the lab's tests
passed, and no code had to change. v0.13.1 changes only the time: the output was the
same again, and the sieve takes 8 percent less. v0.13.2, for lists of hundreds of phrases,
changed neither here. v0.14.0 adds railroad diagrams and changes what `EBNF` prints, which the
lab doesn't call. Its code was rehearsed at grammar e87caec2928568d209db373a908feed484ea7e28, after which only how EBNF is
printed changed: the output was the same as on v0.13.2, and the lab's tests passed. So go
straight to v0.14.0, and read all five releases' Upgrading.

**Steps:**

1. Take up the version by
   [Taking up a new grammar](docs/MAINTAINING.md#taking-up-a-new-grammar),
   and commit it alone, as `build: grammar v0.14.0`.
2. Read the guide's
   [Declaring a grammar native](https://github.com/nukopian/grammar/blob/main/docs/HOWTO.md#declaring-a-grammar-native),
   which has what to look for in code that reads the matches. What a scalar
   action writes to its match isn't in a native one.
3. Add `Native()` to one grammar in `internal/grammars`, `internal/sections`
   or `internal/wording`, and change what reads it. Compare the whole output
   with the run before, time both, and commit it. Then the next.
   `internal/facts` already asks for native matches with `FindAllNative`, which
   goes on working, and can become `FindAll` once its grammars are declared.
4. Note where grammar got in the way, in its roadmap or `TODO.md`.

**Done when:** the lab is on v0.14.0, and each grammar is declared native with
the output unchanged, or a commit says why it isn't.
