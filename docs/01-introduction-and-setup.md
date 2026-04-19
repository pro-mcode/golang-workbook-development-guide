# Chapter 1: Introduction and Setup

## Goals

By the end of this chapter you should understand:

- What Go is optimized for
- How to install and verify Go
- How Go programs are structured
- What makes Go different from languages with heavier abstraction

## Why Go exists

Go was designed to make software engineering more predictable at scale. Its design favors:

- Fast compilation
- Simple syntax
- Explicit errors
- Strong tooling
- Easy concurrency primitives
- Readable code that teams can maintain together

Go is especially strong for:

- Backend services
- APIs
- CLI tools
- networked systems
- infrastructure software
- data pipelines

## Core ideas to internalize early

- Go keeps the language small on purpose.
- The standard library is a major productivity tool.
- Zero values are useful and intentional.
- Interfaces describe behavior, not inheritance.
- Concurrency is built in, but not free of complexity.

## Installing Go

Install the latest stable version that your team supports. After installation, verify:

```bash
go version
go env
```

You usually only need:

- A Go installation
- A code editor with Go support
- A terminal

## Your first program

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, Go")
}
```

Important parts:

- `package main` marks an executable package.
- `import` pulls in other packages.
- `func main()` is the program entry point.
- `fmt.Println` writes a line to standard output.

Run it with:

```bash
go run ./cmd/hello
```

## Files, packages, and modules

Three levels matter constantly in Go:

- File: one `.go` source file
- Package: one or more files in the same directory with the same package name
- Module: a versioned unit described by `go.mod`

Think of it like this:

- Files organize code locally
- Packages organize code by responsibility
- Modules organize dependency and build boundaries

## The Go toolchain matters

Learn these early:

- `go run`
- `go build`
- `go test`
- `go fmt`
- `go vet`
- `go mod tidy`

Strong Go developers do not only know syntax. They know how to use the toolchain fluently.

## Go mindset vs other ecosystems

If you come from Java, C#, or TypeScript, a few differences may feel strange at first:

- Fewer language features
- No classical inheritance
- Explicit error returns instead of exceptions
- Composition over deep class trees
- Small interfaces over broad framework contracts

Do not fight the language. Go reads best when it stays direct.

## Common beginner mistakes

- Treating Go like Java or Python
- Making packages too abstract too early
- Ignoring error returns
- Overusing pointers when values are simpler
- Building generic frameworks before solving one concrete use case

## Practice checklist

- Install Go and verify `go version`
- Run `go run ./cmd/hello`
- Read `go.mod`
- Skim `README.md` and the chapter list
- Write your own `fmt.Println` variation

## Reflection questions

- Why does Go favor simplicity over feature richness?
- What is the difference between a package and a module?
- Why is the toolchain considered part of the language experience?
