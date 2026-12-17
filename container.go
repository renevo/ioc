package ioc

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
)

const defaultName = ""

// ErrNotFound is wrapped in the panic value raised by MustResolve and MustResolveNamed when no matching registration exists.
var ErrNotFound = errors.New("registration not found")

// Container is a goroutine-safe registry that stores and resolves values by Go type and optional name.
//
// The zero value of Container is ready to use. A Container must not be copied after first use.
type Container struct {
	mu sync.RWMutex
	// parent is immutable after construction in NewChild and safe to read without holding mu.
	parent *Container
	types  map[reflect.Type]map[string]any
}

// New returns an initialized empty Container.
func New() *Container {
	return &Container{}
}

// NewChild returns a new Container that falls back to c when resolving types not registered on the child.
//
// Mutations (Register, Unregister, Clear) on the child never modify c. Child registrations with the same type
// and name shadow registrations on c.
func (c *Container) NewChild() *Container {
	return &Container{parent: c}
}

// Register stores value as the default (unnamed) registration for type T.
// Registering a new value for the same type overwrites the previous registration.
func (c *Container) Register[T any](value T) {
	c.RegisterNamed(defaultName, value)
}

// RegisterNamed stores value for type T under the specified name.
// Registering a new value for the same type and name overwrites the previous registration.
func (c *Container) RegisterNamed[T any](name string, value T) {
	t := reflect.TypeFor[T]()

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.types == nil {
		c.types = make(map[reflect.Type]map[string]any)
	}

	if c.types[t] == nil {
		c.types[t] = make(map[string]any)
	}

	c.types[t][name] = value
}

// Resolve looks up the default (unnamed) registration for type T.
// If not found on c and c has a parent container, Resolve falls back to the parent.
func (c *Container) Resolve[T any]() (value T, found bool) {
	return c.ResolveNamed[T](defaultName)
}

// ResolveNamed looks up the registration for type T under the specified name.
// If not found on c and c has a parent container, ResolveNamed falls back to the parent.
func (c *Container) ResolveNamed[T any](name string) (value T, found bool) {
	t := reflect.TypeFor[T]()

	// Release c.mu manually on both paths instead of using defer so we never hold
	// two container locks at once when falling back to parent.
	c.mu.RLock()
	if raw, ok := c.types[t][name]; ok {
		c.mu.RUnlock()
		return castValue[T](raw), true
	}

	c.mu.RUnlock()

	if c.parent != nil {
		return c.parent.ResolveNamed[T](name)
	}

	var zero T
	return zero, false
}

// MustResolve looks up the default (unnamed) registration for type T and panics with an error wrapping ErrNotFound if absent.
func (c *Container) MustResolve[T any]() T {
	return c.MustResolveNamed[T](defaultName)
}

// MustResolveNamed looks up the registration for type T under the specified name and panics with an error wrapping ErrNotFound if absent.
func (c *Container) MustResolveNamed[T any](name string) T {
	value, found := c.ResolveNamed[T](name)
	if !found {
		t := reflect.TypeFor[T]()
		if name == defaultName {
			panic(fmt.Errorf("ioc: %w for type %v", ErrNotFound, t))
		}

		panic(fmt.Errorf("ioc: %w for type %v with name %q", ErrNotFound, t, name))
	}

	return value
}

// ResolveAll returns all registrations for type T visible from c, including inherited parent registrations.
// When a child overrides a parent registration with the same name, only the child's value is returned.
func (c *Container) ResolveAll[T any]() []T {
	if c.parent != nil {
		named := c.ResolveAllNamed[T]()
		if len(named) == 0 {
			return nil
		}

		results := make([]T, 0, len(named))
		for _, value := range named {
			results = append(results, value)
		}

		return results
	}

	t := reflect.TypeFor[T]()

	c.mu.RLock()
	defer c.mu.RUnlock()

	instances := c.types[t]
	if len(instances) == 0 {
		return nil
	}

	results := make([]T, 0, len(instances))
	for _, raw := range instances {
		results = append(results, castValue[T](raw))
	}

	return results
}

// ResolveAllNamed returns all registrations for type T mapped by their name, including inherited parent registrations.
// When a child overrides a parent registration with the same name, the child's value takes precedence.
func (c *Container) ResolveAllNamed[T any]() map[string]T {
	var results map[string]T

	// Query parent before locking c so we never hold two container locks at once.
	if c.parent != nil {
		results = c.parent.ResolveAllNamed[T]()
	}

	t := reflect.TypeFor[T]()

	c.mu.RLock()
	defer c.mu.RUnlock()

	instances := c.types[t]
	if len(instances) == 0 {
		if results == nil {
			return make(map[string]T)
		}

		return results
	}

	if results == nil {
		results = make(map[string]T, len(instances))
	}

	for name, raw := range instances {
		results[name] = castValue[T](raw)
	}

	return results
}

// Unregister removes the default (unnamed) registration for type T from c.
// It does not affect any parent container.
func (c *Container) Unregister[T any]() {
	c.UnregisterNamed[T](defaultName)
}

// UnregisterNamed removes the registration for type T under the specified name from c.
// It does not affect any parent container.
func (c *Container) UnregisterNamed[T any](name string) {
	t := reflect.TypeFor[T]()

	c.mu.Lock()
	defer c.mu.Unlock()

	instances := c.types[t]
	if len(instances) == 0 {
		return
	}

	delete(instances, name)
	if len(instances) == 0 {
		delete(c.types, t)
	}
}

// Clear removes all registrations from c.
// It does not affect any parent container.
func (c *Container) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.types = nil
}

// castValue converts a stored map value back to T without panicking when an untyped nil was stored for an interface type T.
func castValue[T any](raw any) T {
	if raw == nil {
		var zero T
		return zero
	}

	return raw.(T)
}
