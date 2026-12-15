package rest

import (
	"context"
	"embed"
	"io/fs"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/packages/go/locale"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

//go:embed locales
var shared embed.FS

var standard = catalog(shared)

type catalogKey struct{}

func catalog(sources ...fs.FS) *locale.Catalog {
	loaded, err := locale.Load(sources...)
	if err != nil {
		panic(err)
	}
	return loaded
}

func localized(translations *locale.Catalog, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		next.ServeHTTP(writer, request.WithContext(context.WithValue(request.Context(), catalogKey{}, translations)))
	})
}

func localize(ctx context.Context, accept string, failure *problem.ErrorModel) (string, *problem.ErrorModel) {
	translations, ok := ctx.Value(catalogKey{}).(*locale.Catalog)
	if !ok {
		translations = standard
	}
	tag, printer := translations.Negotiate(accept)
	return tag.String(), failure.Localize(printer)
}

func translate(ctx huma.Context, _ string, value any) (any, error) {
	failure, ok := value.(*problem.ErrorModel)
	if !ok {
		return value, nil
	}
	tag, local := localize(ctx.Context(), ctx.Header("Accept-Language"), failure)
	ctx.SetHeader("Content-Language", tag)
	ctx.AppendHeader("Vary", "Accept-Language")
	return local, nil
}

func Refuse(writer http.ResponseWriter, request *http.Request, failure *problem.ErrorModel) {
	tag, local := localize(request.Context(), request.Header.Get("Accept-Language"), failure)
	writer.Header().Set("Content-Type", "application/problem+json")
	writer.Header().Set("Content-Language", tag)
	writer.Header().Add("Vary", "Accept-Language")
	writer.WriteHeader(failure.Status)
	_ = format.Marshal(writer, local)
}
