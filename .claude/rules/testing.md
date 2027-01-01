---
paths:
  - "**/*_test.go"
---

# Testing conventions (go-openapi)

## Running tests

**Single module repos:**

```sh
go test ./...
```

**Mono-repos (with `go.work`):**

```sh
# All modules
go test work ./...

# Single module
go test ./conv/...
```

Note: in mono-repos, plain `go test ./...` only tests the root module.
The `work` pattern expands to all modules listed in `go.work`.

`go.work` is not committed. If it is missing, run `cp recommended.go.work.txt go.work` first:
without it, `go test work ./...` tests only the root module and still succeeds.

CI runs tests on `{ubuntu, windows} x {stable, oldstable}` with `-race` via `gotestsum`.

## Fuzz tests

```sh
# List all fuzz targets (mono-repos: go test work -list Fuzz ./...)
go test -list Fuzz ./...

# Run a specific target (go test -fuzz cannot span multiple packages)
go test -run='^$' -fuzz='FuzzTargetName$' -fuzztime=1m30s ./package
```

Fuzz corpus lives in `testdata/fuzz/` within each package. CI runs each fuzz target for 1m30s
with a 5m minimize timeout.

## Test framework

`github.com/go-openapi/testify/v2` — a zero-dep fork of `stretchr/testify`.
Because it's a fork, `testifylint` does not work.
