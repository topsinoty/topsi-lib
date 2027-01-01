# topsi-lib

Helpers for writing a module of [topsinoty.com](https://github.com/topsinoty/portfolio). A module never needs them: what it shares with the rest of the system is a contract, and any language that makes a WebAssembly component can implement one.

`go/` helps a module written in Go:

- `types`: the shared types of the contracts, generated from `contracts/types.smithy` by `scripts/contracts/bind.py` in the system's repository.
- `values`: contracts, pins, and the reasons a call is refused or interrupted, as Go errors.
- `wire`: turns those into a contract's results and back, and provides the memory a call writes its arguments into.
- `input`: reads TOML and JSON strictly, and checks them.
- `test`: compares an error with the name it should have.
- `cmd/bind`: writes `bindings/` beside the package that runs it, from the `modules/wit/` that `oscli sync` made in the project (the folder holding `manifest.toml`), using `types` for the shared types. A module runs it with `//go:generate go run github.com/topsinoty/topsi-lib/go/cmd/bind` and `go generate`.

`go test ./...` in `go/` runs its tests. A release of `go/` is a tag `go/v<version>`.
