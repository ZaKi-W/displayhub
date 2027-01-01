// Package server hosts the local HTTP API and the LAN peer endpoint.
package server

import (
	"context"
	"net"
	"net/http"
	"time"
)

// Route with its handler registered on the mux.
type Route struct {
	Method  string
	Path    string
	Handler http.HandlerFunc
}

// Server wraps an http.Server with its listener.
type Server struct {
	srv *http.Server
	ln  net.Listener
}

// Start binds addr and serves the routes in the background.
// token is queried per request so config reloads take effect immediately.
func Start(addr string, token func() string, routes []Route, logf func(string, ...any)) (*Server, error) {
	mux := http.NewServeMux()
	for _, r := range routes {
		route := r
		mux.HandleFunc(route.Path, func(w http.ResponseWriter, req *http.Request) {
			if t := token(); t != "" {
				got := req.Header.Get("X-Token")
				if got == "" {
					got = req.URL.Query().Get("token")
				}
				if got != t {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
			}
			if req.Method != route.Method {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			route.Handler(w, req)
		})
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	s := &Server{srv: srv, ln: ln}
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			if logf != nil {
				logf("http server stopped: %v", err)
			}
		}
	}()
	return s, nil
}

// Addr returns the bound address.
func (s *Server) Addr() string { return s.ln.Addr().String() }

// Stop gracefully shuts the server down.
func (s *Server) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	_ = s.srv.Shutdown(ctx)
}
