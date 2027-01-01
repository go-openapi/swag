# Instructions for coding agents — swag

This file holds the instructions shared by all agents. `.claude/CLAUDE.md` imports it, and
`.github/copilot-instructions.md` is a symlink to it.

## Project overview

Go mono-repo of utility libraries for the `go-openapi` and `go-swagger` projects: type conversion, JSON and YAML
handling, document loading, file systems, object pools.

The root package `swag` only keeps backward compatibility: its exported functions are deprecated, and most of them
call a sub-package. Add new code to a sub-package, never to the root `*_iface.go` files.

### Modules

Each directory below is a separate go module, published as `github.com/go-openapi/swag/{module}`.

| Module | Purpose |
|--------|---------|
| `.` (root) | Deprecated API that calls the sub-packages |
| `cmdutils` | `CommandLineOptionsGroup`, to describe groups of CLI flags |
| `conv` | Convert strings to and from builtin types, values to and from pointers (generics) |
| `fileutils` | `fs.FS` implementations (`MapFS`, `OverlayFS`, `OpaqueFS`...), uploaded `File`, go search path |
| `jsonname` | **Deprecated**: aliases to `github.com/go-openapi/jsonpointer/jsonname` |
| `jsonutils` | Read and write JSON, `ConcatJSON`, `JSONMapSlice` (ordered keys), registry of JSON adapters |
| `jsonutils/adapters/easyjson` | JSON adapter for `mailru/easyjson` |
| `jsonutils/adapters/testintegration` | Integration tests for the JSON adapters |
| `jsonutils/adapters/testintegration/benchmarks` | Benchmarks for the JSON adapters |
| `jsonutils/fixtures_test` | Test fixtures shared by the JSON modules |
| `loading` | Load JSON or YAML documents from a file, an `fs.FS` or HTTP |
| `mangling` | **Frozen**: name mangling for generated code |
| `netutils` | `SplitHostPort` |
| `pools` | Generic wrappers around `sync.Pool`, with a debug mode that detects misuse |
| `stringutils` | Search in string slices, split and join query parameters |
| `typeutils` | `IsZero` and `IsNil` |
| `yamlutils` | Convert YAML to JSON with `BytesToJSON` and `WriteToJSON` |

Do not add features to `mangling`: send them to `github.com/go-openapi/codegen/mangling`, which replaces it.
Ignore its lint issues too: new linter versions will keep adding some.

### Key dependencies

| Dependency | Role |
|------------|------|
| `go-openapi/go-yaml` | YAML parser used by `yamlutils` and `loading` |
| `go-openapi/jsonpointer` | Provides the types that `jsonname` aliases |
| `go-openapi/testify/v2` | Test assertions |
| `mailru/easyjson` | Required only by `jsonutils/adapters/easyjson` and the modules that test it |

Users import these modules one by one to keep their dependencies small. Put code that needs an optional dependency
in its own module, like `jsonutils/adapters/easyjson`.

## Workspace setup

`go.work` is not committed. Create it from the recommended one:

```sh
cp recommended.go.work.txt go.work
```

Without `go.work`, `go test work ./...` tests only the root module and still succeeds.

Modules find each other through `replace` directives with relative paths. When you add a module, add it to
`recommended.go.work.txt`, and add a `replace` directive to every module that depends on it, directly or not.

## Commands

Run these from the root, with `go.work` in place:

```sh
# Test all modules, with the pool checks enabled like CI does
go test work -race -tags poolsdebug ./...

# Test one module
go test ./conv/...

# Lint the root module only
golangci-lint run

# Lint one module
golangci-lint run ./conv/...

# Format all modules
golangci-lint fmt

# Regenerate the mocks, after a change to jsonutils/adapters/ifaces
go generate .
```

`go generate` runs [mockery](https://github.com/vektra/mockery) v3, from your `PATH`. With go1.27, v3.7.0 fails and v3.10.0 works.
mockery drops the SPDX header of the files it writes: put it back.

## Conventions

Read the detailed rules in `.claude/rules/` before you change the matching files:

| Rule | Applies to |
|------|------------|
| `contributions.md` | every change |
| `go-conventions.md`, `linting.md` | `**/*.go` |
| `technical-writing.md` | `**/*.go`, `**/*.md`, commit messages |
| `testing.md` | `**/*_test.go` |
| `github-workflows-conventions.md` | `.github/workflows/` |

### Summary

- All `.go` files must have SPDX license headers (Apache-2.0).
- Commits require DCO sign-off (`git commit -s`). The author must be a human; list agents as `Co-Authored-By:`.
- Go version policy: support the 2 latest stable Go minor versions.
- Linting: config in `.golangci.yml` (posture: `default: all` with explicit disables).
- Every `//nolint` directive **must** have an inline comment explaining why.
- Test framework: `github.com/go-openapi/testify/v2` (not `stretchr/testify`; `testifylint` does not work).
- Every bug fix or feature needs tests.

### Rules specific to this repository

- **JSON adapters**: add a new JSON library as a separate module that implements the interfaces of
  `jsonutils/adapters/ifaces`, and register it in `adapters.Registry`. See `jsonutils/adapters/easyjson`.
- **Untrusted documents**: `loading` caps documents at 64 MiB (`WithMaxBytes`). `jsonutils` and `yamlutils` limit
  the nesting depth. Keep these limits when you change a parser or a loader, and test them.
- **Network policy**: `loading` does not filter URLs. Callers pass their own client with `WithHTTPClient`.
  The package documentation in `loading/doc.go` explains this; keep it up to date.
- **Announcements**: announce breaking changes and new features in the "Announcements" section of `README.md`.
  A push to `master` posts new entries to Discord.

## CI and release

The workflows call shared workflows from `go-openapi/ci-workflows`. The main ones:

| Workflow | Trigger | Purpose |
|----------|---------|---------|
| `go-test.yml` | PR, push to master | Lint every module, unit tests, fuzz tests, coverage |
| `codeql.yml`, `scanner.yml` | push to master, schedule (`codeql.yml` also on PR) | Security analysis, vulnerability scans |
| `auto-merge.yml` | PR | Approve and merge dependabot updates |
| `webhook-announcements.yml` | push to master changing `README.md` | Post new announcements to Discord |
| `bump-release.yml` | manual | Prepare a release: update the `go.mod` files and tag all modules |
| `tag-release.yml` | tag `v*` | Create the GitHub release |

All modules share the same version number. Do not edit the `go-openapi/swag/*` versions in the `go.mod` files by hand:
`bump-release.yml` updates them.

See the [maintainers documentation](https://go-openapi.github.io/doc-site/maintainers/index.html) for the details.
