# Chapter 5: Structs, Methods, and Interfaces

## Goals

This chapter covers:

- Struct design
- Methods and receivers
- Embedding
- Interfaces
- Composition as a design tool

## Structs

Structs are Go's main way to model data:

```go
type User struct {
	ID    string
	Email string
	Admin bool
}
```

Prefer structs that are:

- focused
- readable
- zero-value friendly when possible

## Constructors

Go does not require constructors, but they are useful when:

- validation is required
- invariants must hold
- defaults matter

Example:

```go
func NewUser(email string) (User, error)
```

If a plain struct literal is clear and safe, use it.

## Methods

Methods attach behavior to types:

```go
func (u User) DisplayName() string
```

Receiver choices:

- value receiver when copying is cheap and mutation is not required
- pointer receiver when mutation is needed or copying would be expensive

Be consistent across a type's methods unless there is a strong reason not to be.

## Embedding

Embedding promotes fields and methods from one type into another:

```go
type AuditFields struct {
	CreatedAt time.Time
}

type Account struct {
	AuditFields
	ID string
}
```

Use embedding for composition, not to simulate inheritance trees.

## Interfaces

Interfaces in Go describe behavior:

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}
```

A type satisfies an interface implicitly if it has the required methods.

This gives Go flexible decoupling without explicit declarations.

## Interface design rules

Good interfaces are usually:

- small
- focused
- defined where they are consumed

Example:

```go
type UserStore interface {
	Save(ctx context.Context, user User) error
}
```

Avoid broad interfaces that collect unrelated behavior.

## Composition over inheritance

Go encourages building systems from small pieces:

- structs for state
- methods for behavior
- interfaces for required capabilities
- packages for boundaries

This tends to produce code that is easier to understand than deep inheritance chains.

## Nil interface traps

Be careful with interfaces and nil:

- a nil interface value is different from an interface holding a typed nil pointer

This can surprise error checks and optional dependency logic.

## Practical design advice

- Start with concrete types
- Add interfaces when you have at least two meaningful consumers or a clear boundary
- Keep methods close to the data they act on
- Prefer returning concrete types from constructors

## Practice

- Run `examples/methods`
- Add a new struct with one value receiver and one pointer receiver
- Create a tiny interface for a notifier or logger
- Refactor a large interface into smaller ones

## Reflection questions

- Why does Go avoid inheritance as a central feature?
- When should you define an interface?
- How does embedding differ from subclassing?
