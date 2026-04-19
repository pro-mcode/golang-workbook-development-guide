# Exercise Set 4: Web and Data

## Exercise 1: Health endpoint

Build an HTTP server with:

- `GET /health`
- JSON response `{ "status": "ok" }`

## Exercise 2: Todo endpoint

Add:

- `GET /todos`
- `POST /todos`

Store data in memory first.

## Exercise 3: Validation

Reject requests that:

- send invalid JSON
- omit a required title
- use an unsupported method

Return useful status codes.

## Exercise 4: Handler tests

Write tests using `httptest` for:

- a successful request
- a validation failure
- an unsupported method

## Exercise 5: SQL repository design

Design a repository for a `Todo` entity with methods such as:

- `List`
- `Create`
- `MarkDone`

Decide which methods need a `context.Context`.

## Exercise 6: CLI plus file I/O

Write a CLI that:

- accepts a file path flag
- reads JSON from the file
- prints a summary to standard output

## Exercise 7: Reflection prompt

Write down:

- what belongs in an HTTP handler
- what belongs in a service layer
- what belongs in a store layer
