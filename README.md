# topsi-lib

Helpers for writing a module of [topsinoty.com](https://github.com/topsinoty/portfolio). A module never needs them: what it shares with the rest of the system is a contract, and any language that makes a WebAssembly component can implement one.

`go/` helps a module written in Go:

- `types`: the shared types of the contracts, generated from the types the system serves. This repository is an [oscli](https://github.com/topsinoty/oscli) project whose `manifest.toml` names that system (`host`), so `oscli sync` and then `go generate` in `go/types` write them again. Until topsinoty.com serves the system, that needs a local `host` remote, for example `oscli remote add -g host ../portfolio/os/share`. They stay in Git, because a Go module that imports them cannot run a generator.
- `values`: contracts, pins, and the reasons a call is refused or interrupted, as Go errors.
- `wire`: turns those into a contract's results and back, and provides the memory a call writes its arguments into.
- `input`: reads TOML and JSON strictly, and checks them.
- `test`: compares an error with the name it should have.
- `cmd/bind`: writes `modules/bindings/` in the project (the folder holding `manifest.toml`), from the `modules/wit/` that `oscli sync` made there, using `types` for the shared types. A module declares it with `go get -tool github.com/topsinoty/topsi-lib/go/cmd/bind` and runs it with `//go:generate go tool bind` and `go generate`.

`go test ./...` in `go/` runs its tests. A release of `go/` is a tag `go/v<version>`.
