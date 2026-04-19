# Go Quick Reference

## Files, packages, modules

- A file is one `.go` source file.
- A package is one directory of `.go` files with the same package name.
- A module is the versioned unit defined by `go.mod`.

## Visibility

- Names starting with uppercase letters are exported.
- Names starting with lowercase letters are package-private.

## Variables and constants

```go
var count int
name := "Ada"
const appName = "workbook"
```

## Control flow

```go
if err != nil { return err }

for i := 0; i < 3; i++ {}
for _, v := range values {}

switch x {
case 1:
default:
}
```

## Functions

```go
func add(a, b int) int { return a + b }
func divide(a, b int) (int, error) { return 0, nil }
func sum(nums ...int) int { return 0 }
```

## Arrays, slices, maps

```go
arr := [3]int{1, 2, 3}
nums := []int{1, 2, 3}
nums = append(nums, 4)

counts := map[string]int{}
counts["go"]++
```

## Structs and methods

```go
type User struct {
	ID string
}

func (u User) String() string { return u.ID }
func (u *User) Rename(id string) { u.ID = id }
```

## Interfaces

```go
type Saver interface {
	Save() error
}
```

- Keep interfaces small.
- Define them where they are consumed.

## Generics

```go
func First[T any](values []T) (T, bool) {
	var zero T
	if len(values) == 0 {
		return zero, false
	}
	return values[0], true
}
```

## Errors

```go
if err != nil {
	return fmt.Errorf("save user: %w", err)
}

if errors.Is(err, ErrNotFound) {}
if errors.As(err, &validationErr) {}
```

## Defer

```go
f, err := os.Open(name)
if err != nil {
	return err
}
defer f.Close()
```

## Concurrency

```go
go work()

select {
case msg := <-ch:
	_ = msg
case <-ctx.Done():
	return ctx.Err()
}
```

Rules:

- sender closes channels
- pass `context.Context`
- use mutexes for shared state, channels for coordination

## Testing

```bash
go test ./...
go test -race ./...
go test -cover ./...
go test -bench=. ./...
```

## Modules

```bash
go mod init example.com/project
go mod tidy
go list -m all
```

## Formatting and analysis

```bash
go fmt ./...
go vet ./...
go doc io.Reader
```

## Useful standard library packages

- `fmt`
- `errors`
- `context`
- `strings`
- `slices`
- `time`
- `os`
- `io`
- `bufio`
- `encoding/json`
- `net/http`
- `sync`
- `testing`

## Production reminders

- Keep handlers thin.
- Wrap errors with context.
- Set HTTP timeouts.
- Measure before optimizing.
- Avoid giant interfaces.
- Prefer boring code that stays readable.
