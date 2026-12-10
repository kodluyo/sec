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
	"html"
)

const (
	htmlHead = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>`
	htmlSep1 = ` — `
	htmlSep2 = ` | `
	htmlMid1 = `</title><style>*{box-sizing:border-box;margin:0}body{min-height:100vh;min-height:100dvh;display:flex;flex-direction:column;justify-content:center;align-items:center;position:relative;padding:24px 24px 64px;background:#0d0f12;color:#f3f4f6;font:16px/1.5 system-ui,-apple-system,sans-serif;text-align:center}h1{font:700 clamp(3.5rem,14vw,5.5rem)/1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:-.04em}p{margin-top:10px;font-size:1.125rem;color:#8b949e}footer{position:absolute;bottom:24px;left:24px;right:24px;font:600 13px/1 ui-monospace,SFMono-Regular,Menlo,monospace;color:#8b949e;letter-spacing:.03em}</style></head><body><main><h1>`
	htmlMid2 = `</h1><p>`
	htmlMid3 = `</p></main><footer>`
	htmlTail = `</footer></body></html>`
)

// ErrorPage renders a minimal, dark-themed full-screen error page
// using a single pre-sized strings.Builder allocation.
func ErrorPage(code, desc, site string) string {
	c := html.EscapeString(code)
	d := html.EscapeString(desc)
	s := html.EscapeString(site)

	var b strings.Builder
	b.Grow(len(htmlHead) + len(htmlSep1) + len(htmlSep2) +
		len(htmlMid1) + len(htmlMid2) + len(htmlMid3) + len(htmlTail) +
		2*(len(c)+len(d)+len(s)))

	b.WriteString(htmlHead)
	b.WriteString(c)
	b.WriteString(htmlSep1)
	b.WriteString(d)
	b.WriteString(htmlSep2)
	b.WriteString(s)
	b.WriteString(htmlMid1)
	b.WriteString(c)
	b.WriteString(htmlMid2)
	b.WriteString(d)
	b.WriteString(htmlMid3)
	b.WriteString(s)
	b.WriteString(htmlTail)

	return b.String()
}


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