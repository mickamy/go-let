# go-let

A tiny helper that brings RSpec-like `let` semantics to Go's `testing` package.

* **Lazy**: the initializer runs on the first `Get(t)` only
* **Memoized**: subsequent `Get(t)` calls return the cached value
* **Cleanup-aware**: integrates with `t.Cleanup()` safely

---

## Installation

```bash
go get github.com/mickamy/go-let
```

---

## Quick Start

```go
package example

import (
	"fmt"
	"testing"

	"github.com/mickamy/go-let"
)

func Example() {
	var inits int
	v := let.New(func(t *testing.T) int {
		inits++
		return 42
	})

	fmt.Println(v.Get(&testing.T{})) // first call initializes
	fmt.Println(v.Get(&testing.T{})) // memoized
	fmt.Println("init count:", inits)
	// Output:
	// 42
	// 42
	// init count: 1
}
```

---

## Core API

```go
// New creates a lazily initialized variable.
func New[T any](init func (*testing.T) T) *Let[T]

// NewErr wraps an initializer that returns (T, error) and fails the test on error.
func NewErr[T any](init func (*testing.T) (T, error)) *Let[T]

// Get returns the value, initializing it once per test scope.
func (l *Let[T]) Get(t *testing.T) T

// Cleanup registers a function to be run at test end via t.Cleanup.
// If called before Get, it is queued and bound on first initialization.
// If called after Get, it binds immediately with the realized value.
func (l *Let[T]) Cleanup(t *testing.T, fn func (T)) *Let[T]

// Reset clears the memoized value so the next Get re-runs init.
func (l *Let[T]) Reset()
```

---

## Use Cases

### 1. Lazy resource initialization

Create expensive resources (e.g., HTTP servers) only when first needed.

```go
srv := let.New(func (t *testing.T) *httptest.Server {
    s := httptest.NewServer(http.HandlerFunc(func (w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "ok")
    }))
    t.Cleanup(s.Close)
    return s
})

resp, _ := http.Get(srv.Get(t).URL)
_ = resp.Body.Close()
```

### 2. Shared test fixtures

Compose dependent fixtures without paying the cost when unused.

```go
user := let.New(func (t *testing.T) User { return User{Name: "Alice"} })
order := let.New(func (t *testing.T) Order { return Order{User: user.Get(t), Item: "Coffee"} })
_ = order.Get(t)
```

### 3. Reusable mocks/stubs

```go
client := let.New(func (t *testing.T) *http.Client { return &http.Client{} })
// reuse client across subtests without global state
_ = client.Get(t)
```

---

## Design Notes

* Initializers are guarded by `sync.Once`, making parallel calls safe.
* `Cleanup` registered before `Get` is deferred and bound at first initialization; if registered after `Get`, it binds
  immediately.
* `Reset` only affects memoization for future `Get` calls; already-bound cleanups still run.

---

## When not to use

* Tests that must start from a clean environment each time
* Resources with global side effects
* Trivial literals (use direct values instead)

---

## License

[MIT](./LICENSE)
