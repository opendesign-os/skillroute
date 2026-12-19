package rest

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

var format = huma.Format{
	Marshal: func(writer io.Writer, value any) error {
		return json.MarshalWrite(writer, value, json.Deterministic(true), jsontext.AllowInvalidUTF8(true))
	},
	Unmarshal: huma.DefaultJSONFormat.Unmarshal,
}

type Options struct {
	Title       string
	Version     string
	Description string
	Prefix      string
	Locales     fs.FS
	Log         *slog.Logger
}

type Server struct {
	huma.API
	multiplexer *http.ServeMux
	handler     http.Handler
}

func NewServer(options Options) *Server {
	if options.Log == nil {
		options.Log = slog.Default()
	}
	config := huma.DefaultConfig(options.Title, options.Version)
	config.DocsPath = ""
	config.Info.Description = options.Description
	config.CreateHooks = nil
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{"bearer": {Type: "http", Scheme: "bearer", BearerFormat: "JWT"}}
	config.Formats = map[string]huma.Format{"application/json": format, "json": format}
	config.OnAddOperation = append(config.OnAddOperation, describe)
	config.Transformers = append(config.Transformers, conceal(options.Log), translate)
	multiplexer := http.NewServeMux()
	handler := otelhttp.NewHandler(localized(catalog(shared, options.Locales), typed(unmatched(multiplexer))), "", otelhttp.WithRouteTracking())
	return &Server{API: huma.NewAPI(config, humago.NewAdapter(multiplexer, options.Prefix)), multiplexer: multiplexer, handler: handler}
}

func (s *Server) Handle(pattern string, handler http.Handler) {
	s.multiplexer.Handle(pattern, handler)
}

func (s *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	s.handler.ServeHTTP(writer, request)
}

func Serve(ctx context.Context, listen string, handler http.Handler) error {
	server := &http.Server{Addr: listen, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
