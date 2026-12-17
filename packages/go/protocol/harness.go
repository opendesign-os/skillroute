package protocol

import (
	"context"
	"strings"
)

type harnessKey struct{}

func NewContext(ctx context.Context, product string) context.Context {
	if product == "" {
		return ctx
	}
	return context.WithValue(ctx, harnessKey{}, product)
}

func Harness(ctx context.Context) string {
	product, _ := ctx.Value(harnessKey{}).(string)
	return product
}

func Product(agent string) string {
	product, _, _ := strings.Cut(strings.TrimSpace(agent), " ")
	return product
}

func Name(product string) string {
	name, _, _ := strings.Cut(product, "/")
	return name
}
