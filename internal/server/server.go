// Package server serves the Huma HTTP API, Server-Sent Events, and the
// embedded web UI for `beaver-backlog serve`. All logic lives in
// internal/core.
package server

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"syscall"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/builtbystef/beaver-backlog/internal/core"
)

// DefaultPort is 4242; Beaver Blueprint uses 4243 so both can run side by
// side. When it is taken, serve falls through to the next free port.
const DefaultPort = 4242

// Options configures Run.
type Options struct {
	Port   int // 0 means DefaultPort or the next free one
	Open   bool
	Static fs.FS // built web UI, the contents of web/dist
}

// NewAPI registers every operation on mux. It does not depend on the
// embedded UI, so the OpenAPI generator builds without web/dist. The spec
// is internal: the docs UI, the OpenAPI and schema routes, and the $schema
// link transformer are all disabled.
func NewAPI(mux *http.ServeMux, b *core.Backlog) huma.API {
	config := huma.DefaultConfig("Beaver Backlog", "v1")
	config.OpenAPIPath = ""
	config.DocsPath = ""
	config.SchemasPath = ""
	config.CreateHooks = nil
	api := humago.New(mux, config)
	h := &handlers{backlog: b}
	h.register(api)
	return api
}

// Run serves the API and UI on 127.0.0.1 until ctx is cancelled.
func Run(ctx context.Context, b *core.Backlog, opts Options) error {
	ln, err := listen(opts.Port)
	if err != nil {
		return err
	}
	port := ln.Addr().(*net.TCPAddr).Port

	mux := http.NewServeMux()
	NewAPI(mux, b)
	mux.Handle("GET /", spa(opts.Static))

	// TODO: start the fsnotify watcher and feed the SSE broker; --open.
	fmt.Printf("http://%s\n", ln.Addr())

	srv := &http.Server{Handler: guard(port, mux)}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// listen binds 127.0.0.1 on port, or on DefaultPort or the next free port
// when port is zero.
func listen(port int) (net.Listener, error) {
	if port != 0 {
		return net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	}
	for p := DefaultPort; p < DefaultPort+100; p++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err == nil {
			return ln, nil
		}
		if !errors.Is(err, syscall.EADDRINUSE) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("no free port in %d-%d", DefaultPort, DefaultPort+99)
}
