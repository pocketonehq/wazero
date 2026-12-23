# wazero

[wazero](https://wazero.io), the WebAssembly runtime in pure Go, for [PocketOne](https://github.com/pocketonehq/pocketone).
It is wazero v1.12.0 with one change, [exit-check.patch](exit-check.patch), and only the packages PocketOne uses.
[UPSTREAM](UPSTREAM) says what was copied.

If you aren't building PocketOne, use [the original](https://github.com/tetratelabs/wazero).

## Why there is a copy

PocketOne stops a WASM call that runs past its time limit, with wazero's `WithCloseOnContextDone`. For that, wazero
v1.12.0 leaves the compiled code on every pass of every loop, to ask Go whether to stop. In a short loop this takes most
of the time: counting primes ran 8 times slower with the limit than it does here. It also asks only in loops, so
a function that keeps calling itself never stops.

The patch counts work instead, and asks once every 1,000 units:

- a loop pass and a function call count as one each
- a bulk memory or table copy counts one per KB
- after anything Go does for the module, such as a host function that sleeps, the next loop pass or call asks

A module that never ends still stops within a few milliseconds of its limit.

wazero's interpreter keeps asking on every loop pass, and with the patch on every function call too. PocketOne uses it to
read what a module says about itself.

There is no setting for this in wazero, and a Go `replace` works only in the main module, so apps that import PocketOne
wouldn't get a patched version under the original name. When wazero has a change like it, PocketOne can go back to
`github.com/tetratelabs/wazero` and this repo can be archived.

## Upgrading

1. Change `version` in [copy.go](copy.go) and run `go run copy.go`. If the patch no longer applies, update it: its paths
   are upstream's.
2. Run `go run copy.go -test` (wazero's own tests and the patch's), `go run copy.go -check` and `go test .`
3. Commit and tag a new version, also when only the patch changed: wazero keeps compiled code on disk in a folder named
   for its version, and must not load code another version made. This module has its own version numbers.
4. Change the version in PocketOne and run the `ext/wasm` tests.

Go's vulnerability and update tools don't recognize a renamed package, so watch upstream for fixes.

Never edit the copied files: change the patch. `go run copy.go -check` compares every file, and CI runs it.

## License

Apache 2.0, as upstream ([LICENSE](LICENSE), [NOTICE](NOTICE)).
