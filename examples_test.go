package ioc_test

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/renevo/ioc/v2"
)

func ExampleContainer() {
	c := ioc.New()

	c.Register(5)
	c.Register[io.Writer](os.Stdout)

	registered := c.MustResolve[int]()
	writer := c.MustResolve[io.Writer]()

	_, _ = fmt.Fprintln(writer, registered)
	// output:
	// 5
}

func ExampleContainer_NewChild() {
	root := ioc.New()
	root.Register("root-service")
	root.Register(42)

	child := root.NewChild()
	child.Register("request-service")

	fmt.Println(child.MustResolve[string]())
	fmt.Println(child.MustResolve[int]())
	fmt.Println(root.MustResolve[string]())
	// output:
	// request-service
	// 42
	// root-service
}

func ExampleRegister() {
	defer ioc.Clear()

	ioc.Register(5)
	ioc.Register[io.Writer](os.Stdout)

	registered, _ := ioc.Resolve[int]()
	writer, _ := ioc.Resolve[io.Writer]()

	_, _ = fmt.Fprintln(writer, registered)
	// output:
	// 5
}

func ExampleRegisterToContext() {
	ctx := ioc.WithContext(context.Background(), ioc.New())

	ioc.RegisterToContext(ctx, 5)
	ioc.RegisterToContext[io.Writer](ctx, os.Stdout)

	registered, _ := ioc.ResolveFromContext[int](ctx)
	writer, _ := ioc.ResolveFromContext[io.Writer](ctx)

	_, _ = fmt.Fprintln(writer, registered)
	// output:
	// 5
}
