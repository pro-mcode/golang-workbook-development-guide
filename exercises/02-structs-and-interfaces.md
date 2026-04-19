# Exercise Set 2: Structs and Interfaces

## Exercise 1: Book model

Create a `Book` struct with:

- `Title`
- `Author`
- `Pages`
- `PublishedYear`

Add a method that returns a one-line summary.

## Exercise 2: Pointer receiver

Add a method that increments the page count estimate or updates a mutable field. Make it a pointer receiver and explain why.

## Exercise 3: Inventory value

Create a `Product` struct and a method that computes total inventory value from:

- unit price
- quantity

## Exercise 4: Small interfaces

Define an interface named `Saver` with one method:

```go
Save() error
```

Create two types that satisfy it and write a function that accepts the interface.

## Exercise 5: Embedding

Create:

- `AuditFields` with `CreatedAt` and `UpdatedAt`
- `Order` that embeds `AuditFields`

Show how promoted fields are accessed.

## Exercise 6: Interface by consumer

Imagine a notification service that only needs to send one message. Define the minimal interface in the consuming package, not the producer package.

## Exercise 7: Nil interface thought experiment

Research or demonstrate the difference between:

- a nil interface
- an interface containing a typed nil pointer

Write down what you observe.
