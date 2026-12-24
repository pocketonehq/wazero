# wazero

A renamed copy of `github.com/tetratelabs/wazero` with two patches. Read [README.md](README.md) first.

- Never edit a copied file. Ours are `copy.go`, `wazero_test.go`, `exit-check.patch`, `stack-limit.patch`, `go.mod`,
  `go.sum`, `README.md`, `AGENTS.md`, `CLAUDE.md` and `.github/`; everything else is written by `go run copy.go`.
- `go run copy.go -check` must pass on every commit. After a change to a patch, `go run copy.go -test` must too.
- Every change to a patch or the upstream version needs a new tag before PocketOne uses it.
- No cgo.
