# Go Development Guide

This guide focuses on how to build Go projects professionally after you understand the core language. Read it alongside the workbook chapters instead of waiting until the end.

## 1. Environment setup

Install Go from the official distribution for your operating system and verify your install:

```bash
go version
go env GOMODCACHE
go env GOPATH
```

Important notes:

- Most developers do not need to set `GOROOT` manually.
- `GOPATH` still exists, but module mode is the default workflow.
- Make sure the Go binary is on your `PATH`.
- Prefer Go 1.22+ for current language and toolchain features.

Useful editor support:

- VS Code with the Go extension
- GoLand
- Vim or Neovim with LSP support

Recommended extra tools:

```bash
go install honnef.co/go/tools/cmd/staticcheck@latest
go install github.com/go-delve/delve/cmd/dlv@latest
go install golang.org/x/tools/gopls@latest
```

## 2. Daily workflow

The most common daily loop in Go is:

1. Pull the latest changes.
2. Run `go test ./...`.
3. Implement one small change.
4. Run `go fmt ./...`.
5. Run `go vet ./...`.
6. Re-run focused tests.
7. Review names, comments, and package boundaries.

Go rewards small, incremental changes. Avoid giant rewrites unless you have strong test coverage.

## 3. Project layout

A practical layout for medium-sized applications:

```text
.
├── cmd/          # Executables
├── internal/     # Private application packages
├── pkg/          # Public reusable packages, only when truly reusable
├── api/          # API schemas or contracts
├── migrations/   # Database migration files
├── testdata/     # Fixture files used by tests
└── docs/         # Design notes and runbooks
```

Guidelines:

- Start simple. Add folders only when they solve a real problem.
- Keep `main` packages thin. Put logic in normal packages.
- Prefer `internal/` when code should not be imported by other modules.
- Avoid creating packages like `utils`, `common`, or `helpers` without a sharp purpose.

## 4. Package design

Strong Go packages usually have:

- One clear responsibility
- Minimal exported surface area
- Zero-value friendly types where possible
- Constructors only when invariants matter
- Interfaces defined by consumers, not producers

Prefer:

- `package user`
- `package store`
- `package billing`

Avoid:

- `package utils`
- `package misc`
- `package manager` when the real domain is unclear

## 5. Naming and style

Follow standard Go style instead of inventing local conventions:

- Use `gofmt` for formatting.
- Pick short names in short scopes and descriptive names at boundaries.
- Avoid stutter like `user.UserService`.
- Use receiver names like `s`, `c`, `r`, or `svc`, not `this`.
- Keep interfaces tiny. One-method interfaces are common and healthy.

Comment rules:

- Comment exported identifiers when the package is meant for reuse.
- Do not comment the obvious.
- Explain why a tricky block exists, not what every line does.

## 6. Errors

Treat errors as first-class control flow:

- Return errors instead of panicking in normal paths.
- Wrap errors with context using `fmt.Errorf("load config: %w", err)`.
- Use `errors.Is` and `errors.As` to inspect wrapped failures.
- Keep user-facing error messages clear and operational messages actionable.

Prefer:

```go
if err := saveUser(ctx, user); err != nil {
	return fmt.Errorf("save user %q: %w", user.ID, err)
}
```

Avoid:

- Returning vague messages like `"something went wrong"`
- Logging an error and then returning it again at every layer
- Using panic for validation or expected failure modes

## 7. Testing strategy

A healthy Go project often uses several test layers:

- Unit tests for small package behavior
- Table-driven tests for variations
- Benchmarks for hotspots
- Fuzz tests for parsers and string handling
- Integration tests for databases, HTTP, or queues

Useful commands:

```bash
go test ./...
go test -run TestSum ./examples/testing/pkg/mathx
go test -cover ./...
go test -race ./...
go test -bench=. ./examples/testing/pkg/...
```

Test design tips:

- Keep tests deterministic.
- Prefer real values over giant mocks.
- Use `testdata/` for fixture files.
- Assert behavior, not implementation details.

## 8. Debugging

Start simple before reaching for a debugger:

- Reproduce with a focused test.
- Add small structured logs.
- Print intermediate values only when needed.
- Use `go test -run ... -v` for narrow feedback.

For deeper inspection, use Delve:

```bash
dlv test ./path/to/package
dlv debug ./cmd/app
```

## 9. Profiling and performance

Performance work in Go should be evidence-driven:

- Measure first with benchmarks and profiles.
- Reduce allocations before chasing micro-optimizations.
- Use `strings.Builder` or `bytes.Buffer` for repeated concatenation.
- Preallocate slices and maps when sizes are known.
- Watch for goroutine leaks and hidden copies.

Common tools:

```bash
go test -bench=. -benchmem ./...
go test -cpuprofile cpu.out ./...
go test -memprofile mem.out ./...
go tool pprof cpu.out
go test -trace trace.out ./...
go tool trace trace.out
```

## 10. Concurrency discipline

Before starting goroutines, answer these questions:

- Who owns the goroutine lifetime?
- How does it stop?
- What happens when the parent request is canceled?
- Who closes the channel?
- Is shared state protected?

Rules of thumb:

- Pass `context.Context` down request paths.
- Close channels from the sender side.
- Prefer `sync.Mutex` for shared mutable state and channels for coordination.
- Avoid spawning unbounded goroutines.

## 11. Configuration and secrets

Prefer explicit configuration:

- Environment variables for deploy-time settings
- Small config structs
- Validation during startup
- Defaults that are safe and visible

Avoid:

- Hidden magic defaults
- Reading env vars from random packages
- Logging secrets
- Hardcoding tokens or credentials in the repo

## 12. HTTP and APIs

When building HTTP services:

- Set server timeouts.
- Validate input early.
- Return JSON consistently.
- Carry request IDs or trace IDs when possible.
- Separate transport logic from business logic.

Keep handlers thin:

- Decode request
- Validate
- Call service layer
- Encode response

## 13. Database work

With `database/sql`:

- Reuse a shared `*sql.DB`
- Understand that `sql.DB` is a pool, not a single connection
- Use contexts for deadlines
- Check `rows.Err()`
- Keep transactions small and explicit

Schema practices:

- Use migrations
- Add indexes intentionally
- Keep domain rules in the application and the database where appropriate

## 14. Documentation and maintenance

Documentation should answer:

- What does this package do?
- How do I run it locally?
- How do I test it?
- What assumptions or invariants matter?
- What are the failure modes?

Helpful files:

- `README.md` for onboarding
- `docs/` for design notes
- `Makefile` for common commands
- runbooks for operational workflows

## 15. Release checklist

- All tests pass
- Race-sensitive code checked with `-race`
- Migrations reviewed
- Config changes documented
- Observability in place
- Rollback plan understood
- Version tagged if needed

## 16. Command cheat sheet

```bash
go mod init example.com/project
go mod tidy
go list ./...
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go test -cover ./...
go test -bench=. ./...
go env
go doc fmt.Println
go run ./cmd/app
go build ./...
go clean -testcache
```

## 17. Common mistakes to avoid

- Overusing interfaces too early
- Creating too many packages too soon
- Hiding control flow with clever abstractions
- Ignoring context cancellation
- Swallowing errors
- Starting with complex frameworks before mastering `net/http`
- Benchmarking without understanding allocations

## 18. The simplest winning mindset

Write the clearest code that solves the current problem, add tests before large refactors, and let the standard library carry as much weight as possible.
