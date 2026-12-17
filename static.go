package ioc

var global = New()

// Register stores value as the default (unnamed) registration for type T in the global container.
func Register[T any](value T) {
	global.Register[T](value)
}

// RegisterNamed stores value for type T under the specified name in the global container.
func RegisterNamed[T any](name string, value T) {
	global.RegisterNamed[T](name, value)
}

// Resolve looks up the default (unnamed) registration for type T in the global container.
func Resolve[T any]() (value T, found bool) {
	return global.Resolve[T]()
}

// ResolveNamed looks up the registration for type T under the specified name in the global container.
func ResolveNamed[T any](name string) (value T, found bool) {
	return global.ResolveNamed[T](name)
}

// MustResolve looks up the default (unnamed) registration for type T in the global container and panics with an error wrapping ErrNotFound if absent.
func MustResolve[T any]() T {
	return global.MustResolve[T]()
}

// MustResolveNamed looks up the registration for type T under the specified name in the global container and panics with an error wrapping ErrNotFound if absent.
func MustResolveNamed[T any](name string) T {
	return global.MustResolveNamed[T](name)
}

// ResolveAll returns all registrations for type T from the global container.
func ResolveAll[T any]() []T {
	return global.ResolveAll[T]()
}

// ResolveAllNamed returns all registrations for type T mapped by their name from the global container.
func ResolveAllNamed[T any]() map[string]T {
	return global.ResolveAllNamed[T]()
}

// Unregister removes the default (unnamed) registration for type T from the global container.
func Unregister[T any]() {
	global.Unregister[T]()
}

// UnregisterNamed removes the registration for type T under the specified name from the global container.
func UnregisterNamed[T any](name string) {
	global.UnregisterNamed[T](name)
}

// Clear removes all registrations from the global container.
func Clear() {
	global.Clear()
}
