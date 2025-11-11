package let

import (
	"sync"
	"testing"
)

// Let represents a lazily initialized, memoized value
// whose lifecycle is bound to the calling test via t.Cleanup.
//
// Design notes:
//   - First Get(t) runs init once (sync.Once).
//   - Cleanup(fn) registered before Get() is deferred until first Get(),
//     then bound to t.Cleanup with the realized value.
//   - Cleanup(fn) called after Get() binds immediately to t.Cleanup.
//   - Reset() clears memoized value and pending cleanups; the next Get()
//     will re-run init. (Cleanups scheduled in a previous test run are
//     already bound to that test's t.Cleanup and will still run.)
type Let[T any] struct {
	once     sync.Once
	mu       sync.RWMutex
	init     func(*testing.T) T
	val      T
	inited   bool
	cleanups []func(T)
}

// New creates a new lazy variable. The init function runs once on the first Get(t).
func New[T any](init func(*testing.T) T) *Let[T] {
	return &Let[T]{init: init}
}

// NewErr is a convenience for an init function that returns (T, error).
// If init returns an error, it calls t.Fatalf within Get(t).
func NewErr[T any](init func(*testing.T) (T, error)) *Let[T] {
	return New(func(t *testing.T) T {
		v, err := init(t)
		if err != nil {
			t.Fatalf("let: init error: %v", err)
		}
		return v
	})
}

// Get returns the value, initializing it if necessary.
// The provided *testing.T is used to bind any deferred cleanups to the test lifecycle.
func (l *Let[T]) Get(t *testing.T) T {
	// Initialize once
	l.once.Do(func() {
		v := l.init(t)

		l.mu.Lock()
		l.val = v
		l.inited = true
		// Bind any deferred cleanups now that we have a concrete value.
		for _, c := range l.cleanups {
			fn := c // copy for closure safety
			t.Cleanup(func() { fn(l.val) })
		}
		l.mu.Unlock()
	})

	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.val
}

// Cleanup registers a cleanup function that runs after the test ends.
// If Get() has already initialized the value, this registers immediately
// with t.Cleanup. Otherwise it defers registration until the first Get().
func (l *Let[T]) Cleanup(t *testing.T, fn func(T)) *Let[T] {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.inited {
		val := l.val
		t.Cleanup(func() { fn(val) })
	} else {
		l.cleanups = append(l.cleanups, fn)
	}
	return l
}

// Reset clears the cached value and pending (not-yet-bound) cleanups.
// The next Get() will re-run init.
func (l *Let[T]) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.once = sync.Once{}
	l.inited = false
	var zero T
	l.val = zero
	l.cleanups = nil
}
