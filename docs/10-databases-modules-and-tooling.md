# Chapter 10: Databases, Modules, and Tooling

## Goals

This chapter covers:

- Go modules
- dependency management
- workspaces
- database access with `database/sql`
- high-value Go commands

## Modules

Modules are the unit of dependency versioning and build boundaries in modern Go.

Core commands:

```bash
go mod init example.com/project
go mod tidy
go get example.com/some/module@latest
go list -m all
```

Keep `go.mod` and `go.sum` under version control.

## Dependencies

Good dependency habits:

- prefer the standard library first
- add libraries for real leverage, not fashion
- understand the maintenance status of what you add
- keep transitive risk low

## Workspaces

`go work` helps when developing across multiple modules at once.

Useful when:

- you maintain several related modules
- you are testing local changes across repositories

Keep it as a development convenience, not a replacement for clean module boundaries.

## `database/sql`

Go's SQL package gives you a stable abstraction over drivers:

- `sql.DB` is a pool
- `QueryContext` and `ExecContext` accept contexts
- `rows.Next()` iterates
- `rows.Err()` must be checked

Typical advice:

- share a long-lived `*sql.DB`
- set connection pool limits intentionally
- keep transactions explicit and short
- scan carefully into the right types

## Database design habits

- use migrations
- model constraints in the schema where appropriate
- keep queries understandable
- measure slow paths before inventing caching layers

When a domain gets complex, consider a repository layer, but do not hide SQL so aggressively that it becomes impossible to reason about performance.

## Useful tooling commands

```bash
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go test -cover ./...
go doc io.Reader
go env
go list ./...
```

## `go generate`

Use `go generate` for repeatable code generation steps like:

- mock generation
- stringer output
- embedded assets

Keep generated files out of the hand-written core logic.

## Practice

- Initialize a fresh module in a scratch directory
- Add and remove a dependency intentionally
- Read the current `go.mod`
- Sketch a repository interface over a SQL-backed entity

## Reflection questions

- Why are modules central to modern Go development?
- What is the difference between `sql.DB` and a single DB connection?
- When is a workspace useful?
