GO ?= go

.PHONY: hello basics collections methods generics errors concurrency cli webapi test race bench fmt vet

hello:
	$(GO) run ./cmd/hello

basics:
	$(GO) run ./examples/basics

collections:
	$(GO) run ./examples/collections

methods:
	$(GO) run ./examples/methods

generics:
	$(GO) run ./examples/generics

errors:
	$(GO) run ./examples/errors

concurrency:
	$(GO) run ./examples/concurrency

cli:
	$(GO) run ./examples/cli --name "Workbook" --n 2

webapi:
	$(GO) run ./examples/webapi

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

bench:
	$(GO) test -bench=. ./examples/testing/pkg/...

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...
