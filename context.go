package ioc

import (
	"context"
	"errors"
)

// ErrContainerNotInContext is used when a context helper is called with a context that does not contain a Container.
var ErrContainerNotInContext = errors.New("container not found in context")

type contextKey struct{}

// WithContext returns a copy of ctx carrying the supplied container.
// Retrieve it later with FromContext.
func WithContext(ctx context.Context, container *Container) context.Context {
	return context.WithValue(ctx, contextKey{}, container)
}

// FromContext returns the Container stored in ctx, or nil if no container is present.
func FromContext(ctx context.Context) *Container {
	if ctx == nil {
		return nil
	}

	container, _ := ctx.Value(contextKey{}).(*Container)
	return container
}

func mustFromContext(ctx context.Context) *Container {
	container := FromContext(ctx)
	if container == nil {
		panic(ErrContainerNotInContext)
	}

	return container
}

// RegisterToContext stores value as the default (unnamed) registration for type T in the container carried by ctx.
// Panics with ErrContainerNotInContext if ctx does not contain a container.
func RegisterToContext[T any](ctx context.Context, value T) {
	mustFromContext(ctx).Register[T](value)
}

// RegisterNamedToContext stores value for type T under the specified name in the container carried by ctx.
// Panics with ErrContainerNotInContext if ctx does not contain a container.
func RegisterNamedToContext[T any](ctx context.Context, name string, value T) {
	mustFromContext(ctx).RegisterNamed[T](name, value)
}

// ResolveFromContext looks up the default (unnamed) registration for type T in the container carried by ctx.
// Panics with ErrContainerNotInContext if ctx does not contain a container.
func ResolveFromContext[T any](ctx context.Context) (value T, found bool) {
	return mustFromContext(ctx).Resolve[T]()
}

// ResolveNamedFromContext looks up the registration for type T under the specified name in the container carried by ctx.
// Panics with ErrContainerNotInContext if ctx does not contain a container.
func ResolveNamedFromContext[T any](ctx context.Context, name string) (value T, found bool) {
	return mustFromContext(ctx).ResolveNamed[T](name)
}

// MustResolveFromContext looks up the default (unnamed) registration for type T in the container carried by ctx and panics with an error wrapping ErrNotFound if absent.
// Panics with ErrContainerNotInContext if ctx does not contain a container.
func MustResolveFromContext[T any](ctx context.Context) T {
	return mustFromContext(ctx).MustResolve[T]()
}

// MustResolveNamedFromContext looks up the registration for type T under the specified name in the container carried by ctx and panics with an error wrapping ErrNotFound if absent.
// Panics with ErrContainerNotInContext if ctx does not contain a container.
func MustResolveNamedFromContext[T any](ctx context.Context, name string) T {
	return mustFromContext(ctx).MustResolveNamed[T](name)
}

// ResolveAllFromContext returns all registrations for type T from the container carried by ctx.
// Panics with ErrContainerNotInContext if ctx does not contain a container.
func ResolveAllFromContext[T any](ctx context.Context) []T {
	return mustFromContext(ctx).ResolveAll[T]()
}

// ResolveAllNamedFromContext returns all registrations for type T mapped by their name from the container carried by ctx.
// Panics with ErrContainerNotInContext if ctx does not contain a container.
func ResolveAllNamedFromContext[T any](ctx context.Context) map[string]T {
	return mustFromContext(ctx).ResolveAllNamed[T]()
}

// UnregisterFromContext removes the default (unnamed) registration for type T from the container carried by ctx.
// Panics with ErrContainerNotInContext if ctx does not contain a container.
func UnregisterFromContext[T any](ctx context.Context) {
	mustFromContext(ctx).Unregister[T]()
}

// UnregisterNamedFromContext removes the registration for type T under the specified name from the container carried by ctx.
// Panics with ErrContainerNotInContext if ctx does not contain a container.
func UnregisterNamedFromContext[T any](ctx context.Context, name string) {
	mustFromContext(ctx).UnregisterNamed[T](name)
}
