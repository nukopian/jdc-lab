# To do

## Take up grammar v0.17.0, then declare the grammars native

**From:** grammar's session, 2026-12-30 (grammar fa9656d5e50cb7b81a9ef5f730fbb2fa80bcd7ed),
and 2027-01-01 for v0.17.0 (grammar d4e509ab058a3c48fcbad4cf7e1dd5b74a3ee126)
**Waiting on:** nothing; grammar v0.17.0 is out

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
straight to v0.17.0, and read all eight releases' Upgrading.

v0.15.0 changes how a `token` gives things back, and what a name on brackets captures. Its
code was rehearsed at grammar 75bed48ce0710b606ed6d4296843a0de294fb383, after which only tests and documents changed:
the output was the same as on v0.14.0, the lab's tests passed, and the lab's grammars have none
of the forms it changes. "Taking it up" in grammar's
[record of the release](https://github.com/nukopian/grammar/blob/main/docs/changes/2026-0077-wash-up-since-v0.14.0.md#taking-it-up)
lists them.

v0.16.0 changes what a name in front of a call captures, as in `$<z>=<q=p>`, and in front of a repeat with
`%%`. The lab's grammars have neither. "Taking it up" in grammar's
[record of the change](https://github.com/nukopian/grammar/blob/main/docs/changes/2026-0078-a-second-name-on-a-call.md#taking-it-up)
has each form.

v0.17.0 makes grammar match as Raku does in many more places, and refuses some grammars it used to take. The lab's
grammars have none of the forms that changed: no repeat is frugal or has a `!`, no word list follows a `||`, and the only
pattern lists are in a `token`, and not repeated. "Taking it up" in grammar's
[record of the change](https://github.com/nukopian/grammar/blob/main/docs/changes/2027-0003-every-pair-of-raku-syntax.md#taking-it-up)
says how to find each.

**The version is done, on the branch `build/grammar-v0.17.0`,** on 2027-01-01: three commits, to v0.15.0, v0.16.0 and
v0.17.0, which change only `go.mod` and `go.sum`. It replaces the branches for v0.15.0 and v0.16.0, which can be deleted. The whole output over 29,597 ads is the same as on v0.11.0, and the tests of
all 35 packages pass. It waits there because grammar's next clean-up (its roadmap's 2026-0072) will be
tried on it before that's released, but nothing stops it being merged first.

**Steps:**

1. Rebase `build/grammar-v0.17.0` onto `develop` and fast-forward it in. If `develop` has changed what a
   grammar matches since, compare the output again first, by
   [Taking up a new grammar](docs/MAINTAINING.md#taking-up-a-new-grammar).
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

**Done when:** the lab is on v0.17.0, and each grammar is declared native with
the output unchanged, or a commit says why it isn't.
