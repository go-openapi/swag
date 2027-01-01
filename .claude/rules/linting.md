---
paths:
  - "**/*.go"
---

# Linting conventions (go-openapi)

```sh
# Single module repos, or the root module of a mono-repo
golangci-lint run

# Another module of a mono-repo (with `go.work`)
golangci-lint run ./conv/...
```

In a mono-repo, `golangci-lint run` from the root does not check the other modules. CI checks them all.

Config: `.golangci.yml` — posture is `default: all` with explicit disables.
See the [style guide](https://go-openapi.github.io/doc-site/contributing/style/index.html) for the rationale behind each disabled linter.

Key rules:
- Every `//nolint` directive **must** have an inline comment explaining why.
- Prefer disabling a linter over scattering `//nolint` across the codebase.
