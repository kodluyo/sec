package ser

/*
srv, mux, err := ser.Listen("0.0.0.0:80")
if err != nil {
	log.Fatal(err)
}

mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
})

fmt.Println("Dinleniyor:", srv.Addr())

if err := srv.Start(); err != nil {
	log.Fatal(err)
}
*/


import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

type ServerConfig struct {
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxHeaderBytes    int
}

func defaultServerConfig() ServerConfig {
	return ServerConfig{
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}

type Server struct {
	HTTP *http.Server
	ln   net.Listener
}

func Listen(addr string, opts ...ServerConfig) (*Server, *http.ServeMux, error) {
	cfg := defaultServerConfig()
	if len(opts) > 0 {
		cfg = opts[0]
	}

	ln, err := openListener(addr)
	if err != nil {
		return nil, nil, err
	}

	mux := http.NewServeMux()
	srv := &Server{
		ln: ln,
		HTTP: &http.Server{
			Handler:           mux,
			ReadHeaderTimeout: cfg.ReadHeaderTimeout,
			ReadTimeout:       cfg.ReadTimeout,
			WriteTimeout:      cfg.WriteTimeout,
			IdleTimeout:       cfg.IdleTimeout,
			MaxHeaderBytes:    cfg.MaxHeaderBytes,
		},
	}

	return srv, mux, nil
}

func (s *Server) Start() error {
	err := s.HTTP.Serve(s.ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) Stop(ctx context.Context) error {
	return s.HTTP.Shutdown(ctx)
}

func (s *Server) Addr() net.Addr {
	return s.ln.Addr()
}

func openListener(addr string) (net.Listener, error) {
	if !strings.Contains(addr, "/") {
		return net.Listen("tcp", addr)
	}

	if err := os.Remove(addr); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("eski socket silinemedi (%s): %w", addr, err)
	}

	ln, err := net.Listen("unix", addr)
	if err != nil {
		return nil, fmt.Errorf("unix socket açılamadı (%s): %w", addr, err)
	}

	if err := os.Chmod(addr, 0660); err != nil {
		_ = ln.Close()
		return nil, fmt.Errorf("socket izni ayarlanamadı (%s): %w", addr, err)
	}

	return ln, nil
}