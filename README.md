# Inversion Of Control Container

[![Go Reference](https://pkg.go.dev/badge/github.com/renevo/ioc/v2.svg)](https://pkg.go.dev/github.com/renevo/ioc/v2)
[![Go Report Card](https://goreportcard.com/badge/github.com/renevo/ioc)](https://goreportcard.com/report/github.com/renevo/ioc)
[![Test](https://github.com/renevo/ioc/actions/workflows/test.yml/badge.svg)](https://github.com/renevo/ioc/actions/workflows/test.yml)

A simple, goroutine-safe container for facilitating the Inversion of Control pattern in Go. This is not a dependency injection framework, just a type-safe container for sharing values and interfaces across an application.

Requires **Go 1.27+** (uses Go 1.27 generic methods on `*ioc.Container`).

## Install

```bash
go get github.com/renevo/ioc/v2
```

## Usage

### Direct Container

Create a container with `ioc.New()` (or use the zero value `&ioc.Container{}`):

```go
c := ioc.New()

c.Register[io.Writer](os.Stdout)
c.RegisterNamed[io.Writer]("discard", io.Discard)

w, ok := c.Resolve[io.Writer]()
discard := c.MustResolveNamed[io.Writer]("discard")
all := c.ResolveAllNamed[io.Writer]()
```

Note that because Go 1.27 generic methods cannot satisfy interfaces, pass `*ioc.Container` directly rather than defining an interface over its generic methods.

### Scoped Child Containers

Use `c.NewChild()` to create a child container that falls back to its parent on `Resolve*` calls while keeping mutations (`Register*`, `Unregister*`, `Clear`) isolated to the child:

```go
root := ioc.New()
root.Register[Logger](appLogger)

reqContainer := root.NewChild()
reqContainer.Register[Logger](requestLogger)
```

### Context Access

Attach a container to a `context.Context` with `ioc.WithContext` and retrieve it with `ioc.FromContext(ctx)`, or use the context helper functions (`ioc.RegisterToContext`, `ioc.ResolveFromContext`, etc.):

```go
ctx := ioc.WithContext(context.Background(), ioc.New())

ioc.RegisterToContext[io.Writer](ctx, os.Stdout)
w, ok := ioc.ResolveFromContext[io.Writer](ctx)
```

### Global Access

Package-level functions (`ioc.Register`, `ioc.Resolve`, `ioc.MustResolve`, `ioc.Clear`, etc.) operate on a default global `*ioc.Container`. This package contains no `init()` functions.
