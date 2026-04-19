# Chapter 12: Architecture, Patterns, and Next Steps

## Goals

This chapter covers:

- package boundaries
- service structure
- dependency management
- common patterns
- a path from learner to production developer

## Keep architecture earned, not invented

A strong Go codebase usually grows by solving real problems incrementally. Avoid importing a heavy architecture template before you understand the application's actual needs.

Start with:

- one module
- a small `cmd/`
- a few focused packages
- tests around important behavior

Then split further when pressure appears.

## A practical service shape

Many Go services fit this pattern:

```text
cmd/api
internal/config
internal/httpapi
internal/service
internal/store
internal/domain
```

Rough responsibilities:

- `cmd/api`: startup and wiring
- `config`: environment and validation
- `httpapi`: transport layer
- `service`: business rules
- `store`: persistence
- `domain`: core types and invariants

## Dependency direction

Try to keep dependencies pointing inward toward domain logic, not outward toward infrastructure details.

This makes testing and refactoring easier.

## Common patterns that fit Go well

- thin handlers
- explicit service methods
- repository interfaces only where substitution matters
- composition over inheritance
- small adapters around external systems
- background workers with context cancellation

## Patterns to use carefully

- generic helper layers that hide the domain
- huge interface packages
- magic dependency injection containers
- global mutable state
- framework-first design

## Configuration and startup

Startup code should:

1. Load config
2. Validate config
3. Create dependencies
4. Wire handlers or commands
5. Start the program

Fail fast during startup when required configuration is missing.

## Observability

Even small services benefit from:

- structured logs
- basic metrics
- request tracing where appropriate
- health endpoints

If a service fails in production, observability determines how quickly you recover.

## Security and reliability habits

- validate inputs
- set HTTP timeouts
- use principle of least privilege for credentials
- keep dependencies updated
- review panic paths and shutdown behavior
- think about idempotency for retries

## Suggested next projects

- Build a task API with tests and graceful shutdown
- Build a CLI that reads config, parses flags, and writes JSON
- Build a worker service with retries and backpressure
- Build a small CRUD service backed by SQL

## How to keep learning after this workbook

- Read more of the standard library source
- Study high-quality open source Go services
- Practice writing tests before abstractions
- Rebuild the same tool twice: once simply, once more cleanly
- Profile a project and explain the findings

## Final reminders

- Write the obvious thing first.
- Let packages reflect the domain, not vague utility buckets.
- Use interfaces as seams, not decorations.
- Keep cancellation, errors, and observability visible.
- Learn to love boring, reliable code.
