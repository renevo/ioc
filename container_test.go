package ioc_test

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"

	"github.com/renevo/ioc/v2"
)

type testWriter struct {
	id string
}

func (testWriter) Write(p []byte) (int, error) {
	return len(p), nil
}

func assertPanicsWithError(t *testing.T, want error, fn func()) {
	t.Helper()

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatalf("expected panic wrapping %v, but did not panic", want) // missing panic violates contract
		}

		err, ok := recovered.(error)
		if !ok {
			t.Fatalf("expected panic value to implement error, got %T (%v)", recovered, recovered) // panic value must be an error
		}

		if !errors.Is(err, want) {
			t.Fatalf("expected panic error wrapping %v, got %v", want, err) // panic error must wrap expected sentinel
		}
	}()

	fn()
}

func TestContainerBasicOperations(t *testing.T) {
	t.Run("zero value container is usable", func(t *testing.T) {
		var c ioc.Container

		if _, found := c.Resolve[int](); found {
			t.Fatalf("expected empty container lookup to return not found") // zero-value container starts empty
		}

		if all := c.ResolveAll[int](); len(all) != 0 {
			t.Fatalf("expected 0 items from empty ResolveAll, got %d", len(all)) // empty container yields no items
		}

		if named := c.ResolveAllNamed[int](); len(named) != 0 {
			t.Fatalf("expected 0 items from empty ResolveAllNamed, got %d", len(named)) // empty container yields empty map
		}

		c.Register(42)

		got, found := c.Resolve[int]()
		if !found || got != 42 {
			t.Fatalf("expected (42, true), got (%d, %v)", got, found) // zero-value container initializes lazily on Register
		}
	})

	t.Run("interfaces named values factories and overwrites", func(t *testing.T) {
		c := ioc.New()

		primary := &testWriter{id: "primary"}
		replacement := &testWriter{id: "replacement"}

		c.Register[io.Writer](primary)
		c.RegisterNamed[io.Writer]("discard", io.Discard)

		type writerFactory func() io.Writer
		c.Register[writerFactory](func() io.Writer { return io.Discard })

		got, found := c.Resolve[io.Writer]()
		if !found || got != primary {
			t.Fatalf("expected primary writer, got (%v, %v)", got, found) // default interface registration must resolve
		}

		named, found := c.ResolveNamed[io.Writer]("discard")
		if !found || named != io.Discard {
			t.Fatalf("expected io.Discard, got (%v, %v)", named, found) // named interface registration must resolve
		}

		if _, found := c.Resolve[int](); found {
			t.Fatalf("expected unregistered int to return not found") // unregistered type must not resolve
		}

		factory, found := c.Resolve[writerFactory]()
		if !found || factory == nil {
			t.Fatalf("expected registered factory, got (%v, %v)", factory, found) // function type registration must resolve
		}

		if n, err := factory().Write([]byte("ok")); err != nil || n != 2 {
			t.Fatalf("expected factory writer to write 2 bytes, got (%d, %v)", n, err) // resolved factory must be callable
		}

		// Overwrite default registration and verify both Resolve and ResolveAllNamed reflect it.
		c.Register[io.Writer](replacement)

		got, found = c.Resolve[io.Writer]()
		if !found || got != replacement {
			t.Fatalf("expected overwritten writer, got (%v, %v)", got, found) // re-registering same type must overwrite
		}

		all := c.ResolveAll[io.Writer]()
		if len(all) != 2 {
			t.Fatalf("expected 2 writers from ResolveAll, got %d", len(all)) // ResolveAll includes default and named entries
		}

		allNamed := c.ResolveAllNamed[io.Writer]()
		if len(allNamed) != 2 {
			t.Fatalf("expected 2 writers from ResolveAllNamed, got %d", len(allNamed)) // ResolveAllNamed includes both entries
		}

		if allNamed[""] != replacement {
			t.Fatalf("expected default entry to be replacement, got %v", allNamed[""]) // default entry uses empty string key
		}

		if allNamed["discard"] != io.Discard {
			t.Fatalf("expected discard entry to be io.Discard, got %v", allNamed["discard"]) // named entry preserves its key
		}
	})
}

func TestContainerNilRegistrations(t *testing.T) {
	c := ioc.New()

	c.Register[io.Writer](nil)
	c.RegisterNamed[*testWriter]("nil-ptr", nil)

	gotWriter, found := c.Resolve[io.Writer]()
	if !found || gotWriter != nil {
		t.Fatalf("expected (nil, true) for nil interface registration, got (%v, %v)", gotWriter, found) // nil interface resolves without panicking
	}

	gotPtr, found := c.ResolveNamed[*testWriter]("nil-ptr")
	if !found || gotPtr != nil {
		t.Fatalf("expected (nil, true) for nil pointer registration, got (%v, %v)", gotPtr, found) // typed nil pointer resolves without panicking
	}

	allWriters := c.ResolveAll[io.Writer]()
	if len(allWriters) != 1 || allWriters[0] != nil {
		t.Fatalf("expected [nil] from ResolveAll, got %v", allWriters) // ResolveAll handles nil interface entries safely
	}

	allNamedWriters := c.ResolveAllNamed[io.Writer]()
	if len(allNamedWriters) != 1 || allNamedWriters[""] != nil {
		t.Fatalf("expected map with nil entry from ResolveAllNamed, got %v", allNamedWriters) // ResolveAllNamed handles nil interface entries safely
	}
}

func TestContainerMustResolve(t *testing.T) {
	c := ioc.New()
	c.Register("hello")
	c.RegisterNamed("alt", "world")

	if got := c.MustResolve[string](); got != "hello" {
		t.Fatalf("expected hello, got %q", got) // MustResolve returns registered default value
	}

	if got := c.MustResolveNamed[string]("alt"); got != "world" {
		t.Fatalf("expected world, got %q", got) // MustResolveNamed returns registered named value
	}

	assertPanicsWithError(t, ioc.ErrNotFound, func() {
		_ = c.MustResolve[int]()
	})

	assertPanicsWithError(t, ioc.ErrNotFound, func() {
		_ = c.MustResolveNamed[string]("missing")
	})
}

func TestContainerUnregisterAndClear(t *testing.T) {
	c := ioc.New()

	// Unregistering on an empty container must be a safe no-op.
	c.Unregister[string]()
	c.UnregisterNamed[string]("missing")

	c.Register("default")
	c.RegisterNamed("secondary", "second")
	c.Register(100)

	c.Unregister[string]()

	if _, found := c.Resolve[string](); found {
		t.Fatalf("expected default string to be unregistered") // Unregister removes default entry
	}

	if got, found := c.ResolveNamed[string]("secondary"); !found || got != "second" {
		t.Fatalf("expected secondary string to remain, got (%q, %v)", got, found) // Unregister preserves other named entries
	}

	c.UnregisterNamed[string]("secondary")

	if all := c.ResolveAll[string](); len(all) != 0 {
		t.Fatalf("expected 0 strings after removing last entry, got %d", len(all)) // removing last named entry leaves type empty
	}

	c.Clear()

	if _, found := c.Resolve[int](); found {
		t.Fatalf("expected int to be removed by Clear") // Clear removes all types
	}

	// Container remains usable after Clear.
	c.Register(200)

	if got := c.MustResolve[int](); got != 200 {
		t.Fatalf("expected 200 after re-registering post-Clear, got %d", got) // Clear leaves container ready for reuse
	}
}

func TestContainerNewChild(t *testing.T) {
	root := ioc.New()
	root.Register("root-default")
	root.RegisterNamed("shared", "from-root")
	root.Register(10)

	child := root.NewChild()
	child.Register("child-default")
	child.RegisterNamed("child-only", "from-child")

	grandchild := child.NewChild()
	grandchild.RegisterNamed("grandchild-only", "from-grandchild")

	if got := child.MustResolve[string](); got != "child-default" {
		t.Fatalf("expected child override, got %q", got) // child registration shadows parent registration
	}

	if got := child.MustResolveNamed[string]("shared"); got != "from-root" {
		t.Fatalf("expected parent fallback for shared name, got %q", got) // child falls back to parent when name absent
	}

	if got := grandchild.MustResolve[int](); got != 10 {
		t.Fatalf("expected multi-level fallback to root, got %d", got) // fallback traverses arbitrary parent depth
	}

	if got := root.MustResolve[string](); got != "root-default" {
		t.Fatalf("expected root registration unchanged, got %q", got) // child Register must not mutate parent
	}

	named := child.ResolveAllNamed[string]()
	if len(named) != 3 {
		t.Fatalf("expected 3 merged entries, got %d (%v)", len(named), named) // ResolveAllNamed merges parent and child with child precedence
	}

	if named[""] != "child-default" || named["shared"] != "from-root" || named["child-only"] != "from-child" {
		t.Fatalf("unexpected merged map: %v", named) // child value shadows parent default while preserving non-overlapping keys
	}

	all := child.ResolveAll[string]()
	if len(all) != 3 {
		t.Fatalf("expected 3 deduplicated entries from ResolveAll, got %d", len(all)) // ResolveAll must not include shadowed parent entries
	}

	// Unregistering on child removes the shadow and exposes the parent again without mutating parent.
	child.Unregister[string]()

	if got := child.MustResolve[string](); got != "root-default" {
		t.Fatalf("expected fallback to root after child Unregister, got %q", got) // removing child override restores parent visibility
	}

	// Clearing child does not clear parent.
	child.Clear()

	if _, found := child.ResolveNamed[string]("child-only"); found {
		t.Fatalf("expected child-only entry removed by Clear") // Clear removes child's own entries
	}

	if got := child.MustResolve[int](); got != 10 {
		t.Fatalf("expected parent entry still visible after child Clear, got %d", got) // Clear on child must not affect parent
	}
}

func TestGlobalHelpers(t *testing.T) {
	t.Cleanup(ioc.Clear)
	ioc.Clear()

	ioc.Register("global-default")
	ioc.RegisterNamed("extra", "global-extra")

	if got, found := ioc.Resolve[string](); !found || got != "global-default" {
		t.Fatalf("expected global-default, got (%q, %v)", got, found) // global Resolve returns registered default
	}

	if got, found := ioc.ResolveNamed[string]("extra"); !found || got != "global-extra" {
		t.Fatalf("expected global-extra, got (%q, %v)", got, found) // global ResolveNamed returns registered named value
	}

	if got := ioc.MustResolve[string](); got != "global-default" {
		t.Fatalf("expected global-default from MustResolve, got %q", got) // global MustResolve returns value
	}

	if got := ioc.MustResolveNamed[string]("extra"); got != "global-extra" {
		t.Fatalf("expected global-extra from MustResolveNamed, got %q", got) // global MustResolveNamed returns value
	}

	if all := ioc.ResolveAll[string](); len(all) != 2 {
		t.Fatalf("expected 2 entries from global ResolveAll, got %d", len(all)) // global ResolveAll returns all entries
	}

	if named := ioc.ResolveAllNamed[string](); len(named) != 2 {
		t.Fatalf("expected 2 entries from global ResolveAllNamed, got %d", len(named)) // global ResolveAllNamed returns all named entries
	}

	ioc.Unregister[string]()

	if _, found := ioc.Resolve[string](); found {
		t.Fatalf("expected default global string unregistered") // global Unregister removes default entry
	}

	ioc.UnregisterNamed[string]("extra")

	if _, found := ioc.ResolveNamed[string]("extra"); found {
		t.Fatalf("expected named global string unregistered") // global UnregisterNamed removes named entry
	}
}

func TestContextHelpers(t *testing.T) {
	t.Run("missing container returns nil and panics on helpers", func(t *testing.T) {
		var nilCtx context.Context
		if got := ioc.FromContext(nilCtx); got != nil {
			t.Fatalf("expected nil from nil context, got %v", got) // FromContext handles nil context safely
		}

		emptyCtx := context.Background()
		if got := ioc.FromContext(emptyCtx); got != nil {
			t.Fatalf("expected nil from context without container, got %v", got) // FromContext returns nil when absent
		}

		assertPanicsWithError(t, ioc.ErrContainerNotInContext, func() {
			ioc.RegisterToContext(emptyCtx, 1)
		})

		assertPanicsWithError(t, ioc.ErrContainerNotInContext, func() {
			_, _ = ioc.ResolveFromContext[int](emptyCtx)
		})

		assertPanicsWithError(t, ioc.ErrContainerNotInContext, func() {
			_ = ioc.MustResolveFromContext[int](emptyCtx)
		})

		assertPanicsWithError(t, ioc.ErrContainerNotInContext, func() {
			ioc.UnregisterFromContext[int](emptyCtx)
		})
	})

	t.Run("context round trip", func(t *testing.T) {
		c := ioc.New()
		ctx := ioc.WithContext(context.Background(), c)

		if got := ioc.FromContext(ctx); got != c {
			t.Fatalf("expected same container pointer from context") // FromContext returns stored container
		}

		ioc.RegisterToContext(ctx, "ctx-default")
		ioc.RegisterNamedToContext(ctx, "alt", "ctx-alt")

		if got, found := ioc.ResolveFromContext[string](ctx); !found || got != "ctx-default" {
			t.Fatalf("expected ctx-default, got (%q, %v)", got, found) // ResolveFromContext reads default entry
		}

		if got, found := ioc.ResolveNamedFromContext[string](ctx, "alt"); !found || got != "ctx-alt" {
			t.Fatalf("expected ctx-alt, got (%q, %v)", got, found) // ResolveNamedFromContext reads named entry
		}

		if got := ioc.MustResolveFromContext[string](ctx); got != "ctx-default" {
			t.Fatalf("expected ctx-default from MustResolveFromContext, got %q", got) // MustResolveFromContext returns default entry
		}

		if got := ioc.MustResolveNamedFromContext[string](ctx, "alt"); got != "ctx-alt" {
			t.Fatalf("expected ctx-alt from MustResolveNamedFromContext, got %q", got) // MustResolveNamedFromContext returns named entry
		}

		if all := ioc.ResolveAllFromContext[string](ctx); len(all) != 2 {
			t.Fatalf("expected 2 entries from ResolveAllFromContext, got %d", len(all)) // ResolveAllFromContext returns all entries
		}

		if named := ioc.ResolveAllNamedFromContext[string](ctx); len(named) != 2 {
			t.Fatalf("expected 2 entries from ResolveAllNamedFromContext, got %d", len(named)) // ResolveAllNamedFromContext returns all named entries
		}

		ioc.UnregisterFromContext[string](ctx)

		if _, found := ioc.ResolveFromContext[string](ctx); found {
			t.Fatalf("expected default entry removed from context container") // UnregisterFromContext removes default entry
		}

		ioc.UnregisterNamedFromContext[string](ctx, "alt")

		if _, found := ioc.ResolveNamedFromContext[string](ctx, "alt"); found {
			t.Fatalf("expected named entry removed from context container") // UnregisterNamedFromContext removes named entry
		}
	})
}

func TestContainerConcurrency(t *testing.T) {
	root := ioc.New()
	root.Register("seed")

	child := root.NewChild()

	const workers = 8
	const iterations = 200

	var wg sync.WaitGroup
	wg.Add(workers)

	for worker := range workers {
		go func(id int) {
			defer wg.Done()

			for i := range iterations {
				root.Register(i)
				child.RegisterNamed("worker", id)

				_, _ = child.Resolve[int]()
				_, _ = child.Resolve[string]()
				_, _ = child.ResolveNamed[int]("worker")
				_ = child.ResolveAll[int]()
				_ = child.ResolveAllNamed[int]()

				if i%10 == 0 {
					child.UnregisterNamed[int]("worker")
				}
			}
		}(worker)
	}

	wg.Wait()

	if got, found := root.Resolve[string](); !found || got != "seed" {
		t.Fatalf("expected seed registration intact after concurrent operations, got (%q, %v)", got, found) // concurrent access must preserve unrelated registrations
	}
}
