# Chapter 9: HTTP APIs and JSON

## Goals

This chapter covers:

- Building servers with `net/http`
- Routing and handlers
- Request validation
- JSON responses
- Clients, timeouts, and handler testing

## `net/http` first

Go's built-in HTTP support is strong enough for many real systems. Learn it before adopting heavier frameworks.

Benefits:

- simple mental model
- excellent composability
- minimal abstraction overhead
- easy testing with `httptest`

## The shape of a handler

Typical responsibilities:

1. Read request data
2. Validate input
3. Call application logic
4. Encode response
5. Set the right status code

Try to keep business logic out of the handler itself.

## Server setup

A production-minded server should usually set:

- `ReadHeaderTimeout`
- `IdleTimeout`
- reasonable shutdown behavior

You also want:

- structured logs
- request IDs or traces when appropriate
- consistent JSON error responses

## JSON APIs

Common advice:

- Define request and response structs
- Reject invalid or empty input early
- Return machine-consumable error payloads
- Keep field names stable

Example response shape:

```json
{"message":"ok"}
```

## Validation

Validation can be simple without a large framework:

- trim spaces
- check required fields
- validate enum-like values
- validate ranges

Keep validation close to the API boundary so deeper layers receive already-sane data.

## HTTP clients

When making outbound calls:

- set timeouts
- reuse clients instead of recreating them for every call
- pass contexts
- check status codes before decoding success payloads

## Testing handlers

The `httptest` package is excellent for HTTP tests:

- `httptest.NewRequest`
- `httptest.NewRecorder`
- `httptest.NewServer`

This lets you test behavior without standing up a real external server.

## Common pitfalls

- decoding JSON without limiting or validating input
- reading entire large request bodies unnecessarily
- ignoring context cancellation
- creating a new HTTP client on every request path
- mixing storage, validation, and transport logic in one handler

## Practice

- Run `examples/webapi`
- Call `/health` and `/tasks`
- Add a new endpoint
- Write a handler test with `httptest`

## Reflection questions

- What belongs in a handler and what belongs in a service layer?
- Why are server timeouts important?
- Why is consistent JSON error handling valuable?
