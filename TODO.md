# TODO

## Move the lab to Go 1.26.12

**From:** jdc-lab's session, 2026-12-10 (jdc-lab df0357664dc67f779e6f7cd03f4b15a727b4b6ee, the wash-up before v0.12.0)
**Waiting on:** nothing

**What:** CI's govulncheck fails on two `net/http` vulnerabilities in Go
1.26.11, published 2026-12-10: GO-2026-7052 (excessive CPU in
ReverseProxy when forwarding many trailers) and GO-2026-7037, both fixed
in Go 1.26.12. CI takes its Go from `go.mod` (`go-version-file`), which
says `go 1.26.11`. `golang.org/x/net` was already moved to v0.64.0 for
GO-2026-7052's module side.

**Why:** CI stays red until it's done, and v0.12.0 waits on a green CI.

**Steps:**
1. Ask the maintainer before installing: `gvm install go1.26.12 -B`,
   then `gvm use go1.26.12 --default`.
2. Set `go.mod` to `go 1.26.12`; run `go mod tidy` with `GOWORK=off`.
3. Update docs/SETUP.md's Go row (line 22) and its gvm commands (lines
   252-253) in the same commit.
4. Check the Go tools in the gvm pkgset still run (staticcheck,
   benchstat, govulncheck), reinstalling any that don't.
5. `scripts/test-all.sh`, and `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...`
   clean.

**Done when** CI is green on the commit, then release v0.12.0 (the
wash-up is done: df0357664dc67f779e6f7cd03f4b15a727b4b6ee and 4ccae2e).
