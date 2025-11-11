package let_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/mickamy/go-let"
)

func TestLet_GetOnce(t *testing.T) {
	t.Parallel()

	var count atomic.Int32

	v := let.New(func(t *testing.T) int {
		return int(count.Add(1))
	})

	got1 := v.Get(t)
	got2 := v.Get(t)

	if got1 != 1 || got2 != 1 {
		t.Fatalf("want 1 memoized, got %d and %d", got1, got2)
	}
	if count.Load() != 1 {
		t.Fatalf("init should run once, ran %d times", count.Load())
	}
}

func TestLet_Parallel(t *testing.T) {
	t.Parallel()

	var count atomic.Int32
	v := let.New(func(t *testing.T) int {
		return int(count.Add(1))
	})

	var wg sync.WaitGroup
	const N = 16
	results := make([]int, N)

	for i := 0; i < N; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = v.Get(t)
		}(i)
	}
	wg.Wait()

	for i := 0; i < N; i++ {
		if results[i] != 1 {
			t.Fatalf("want memoized value=1, got %d at %d", results[i], i)
		}
	}
	if count.Load() != 1 {
		t.Fatalf("init should run once, ran %d times", count.Load())
	}
}

func TestLet_CleanupBeforeGet(t *testing.T) {
	t.Parallel()

	called := atomic.Bool{}
	v := let.New(func(t *testing.T) int { return 7 })

	t.Run("inner", func(t *testing.T) {
		v.Cleanup(t, func(int) { called.Store(true) })
		_ = v.Get(t)
	})

	if !called.Load() {
		t.Fatal("expected cleanup (registered before Get) to run by subtest end")
	}
}

func TestLet_CleanupAfterGet(t *testing.T) {
	called := atomic.Bool{}
	v := let.New(func(t *testing.T) int { return 9 })

	t.Run("inner", func(t *testing.T) {
		_ = v.Get(t)
		v.Cleanup(t, func(int) { called.Store(true) })
	})

	if !called.Load() {
		t.Fatal("expected cleanup (registered after Get) to run by subtest end")
	}
}

func TestLet_Reset(t *testing.T) {
	t.Parallel()

	var count atomic.Int32
	v := let.New(func(t *testing.T) int { return int(count.Add(1)) })

	if got := v.Get(t); got != 1 {
		t.Fatalf("want 1 on first Get, got %d", got)
	}
	v.Reset()
	if got := v.Get(t); got != 2 {
		t.Fatalf("want 2 after Reset, got %d", got)
	}
}

func TestLet_NewErr_OK(t *testing.T) {
	t.Parallel()

	var called atomic.Bool
	v := let.NewErr(func(t *testing.T) (int, error) {
		called.Store(true)
		return 123, nil
	})

	if got := v.Get(t); got != 123 {
		t.Fatalf("want 123, got %d", got)
	}
	if !called.Load() {
		t.Fatal("expected init to be called")
	}
}
