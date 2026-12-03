package sec

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"html"
	"log"
	"net/http"
	"strings"
	"sync"
	"os"
	"net"
	"errors"
)

type Gate struct {
	mu      sync.Mutex
	path    string
	pass    string
	token   string
	claimed bool
}

// RandomHex belirtilen bayt uzunluğunda büyük harfli onaltılık (hex) dizgi üretir.
func RandomHex(byteLen int) string {
	if byteLen < 1 {
		byteLen = 1
	}
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		log.Fatalf("[X] rastgele deger uretilemedi: %v", err)
	}
	return strings.ToUpper(hex.EncodeToString(b))
}

func NewGate(path, pass string) *Gate {
	cleanPath := "/" + strings.Trim(path, "/")
	if strings.TrimSpace(path) == "" || path == "/" {
		cleanPath = ""
	}

	return &Gate{
		path:  cleanPath,
		pass:  pass,
		token: RandomHex(64),
	}
}

func (g *Gate) Check(w http.ResponseWriter, r *http.Request) bool {
	requestPath := r.URL.Path
	loginRoute := g.path + "/login"
	if requestPath == loginRoute {
		g.handleLogin(w, r)
		return true
	}

	rootRoute := g.path + "/root"
	isRootRoute := requestPath == rootRoute || strings.HasPrefix(requestPath, rootRoute+"/")
	isMountRoute := requestPath == g.path || requestPath == g.path+"/"
	isScript := requestPath == g.path+"/script.js"
	isStyle := requestPath == g.path+"/style.css"
	if !isRootRoute && !isMountRoute && !isScript && !isStyle {
		return false
	}

	if !g.isAuthenticated(r) {
		if isRootRoute || isMountRoute {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
			_, _ = w.Write([]byte(renderLoginHTML(g.path)))
		} else {
			writeSecurityError(w, http.StatusUnauthorized, "Unauthorized")
		}
		return true
	}

	if isMountRoute && requestPath == g.path+"/" && r.URL.RawQuery == "" {
		http.Redirect(w, r, rootRoute, http.StatusFound)
		return true
	}
	return false
}

func (g *Gate) isAuthenticated(r *http.Request) bool {
	cForw, err := r.Cookie("explorer_forw")
	if err != nil {
		return false
	}

	g.mu.Lock()
	claimed := g.claimed
	token := g.token
	g.mu.Unlock()

	if !claimed {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(cForw.Value), []byte(token)) == 1
}

func (g *Gate) handleLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		writeSecurityError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if err := r.ParseForm(); err != nil {
		writeSecurityError(w, http.StatusBadRequest, "Bad Request")
		return
	}

	inputPass := strings.TrimSpace(r.FormValue("password"))

	g.mu.Lock()
	if g.claimed {
		g.mu.Unlock()
		log.Printf("%s AUTH> Login rejected: already claimed", r.RemoteAddr)
		writeSecurityError(w, http.StatusForbidden, "Login closed: session already claimed")
		return
	}

	if g.pass == "" || subtle.ConstantTimeCompare([]byte(inputPass), []byte(g.pass)) != 1 {
		g.mu.Unlock()
		log.Printf("%s AUTH> Failed login attempt", r.RemoteAddr)
		writeSecurityError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// İlk başarılı girişte kilitle ve parolayı bellekten temizle
	g.claimed = true
	g.pass = ""
	token := g.token
	g.mu.Unlock()

	const oneYearSeconds = 365 * 24 * 60 * 60
	http.SetCookie(w, &http.Cookie{
		Name:     "explorer_forw",
		Value:    token,
		Path:     "/",
		MaxAge:   oneYearSeconds,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	log.Printf("%s AUTH> Authenticated and locked successfully", r.RemoteAddr)
	http.Redirect(w, r, g.path+"/", http.StatusFound)
}

func writeSecurityError(w http.ResponseWriter, status int, message string) {
	http.Error(w, message+"\nExplorer", status)
}

func renderLoginHTML(path string) string {
	loginAction := strings.TrimRight(path, "/") + "/login"
	return `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8" />
  <title>Auth Required</title>
  <style>
    html, body {
      margin: 0;
      padding: 0;
      height: 100%;
      width: 100%;
      background: #0d0d0d;
      color: #eee;
      font-family: monospace;
      display: flex;
      align-items: center;
      justify-content: center;
    }
    .box {
      width: 340px;
      padding: 24px;
      border: 1px solid #2b2b2b;
      background: #151515;
      border-radius: 6px;
    }
    input {
      width: 100%;
      padding: 10px;
      margin: 8px 0;
      border: 1px solid #333;
      background: #222;
      color: #fff;
      border-radius: 5px;
      text-align: center;
      font-family: monospace;
      box-sizing: border-box;
    }
    button {
      width: 100%;
      padding: 10px;
      margin-top: 10px;
      background: #2b2b2b;
      color: white;
      border: none;
      border-radius: 5px;
      font-family: monospace;
      text-align: center;
      cursor: pointer;
    }
    button:hover {
      background: #3d3d3d;
    }
  </style>
</head>
<body>
  <form class="box" method="POST" action="` + html.EscapeString(loginAction) + `">
    <input type="password" name="password" placeholder="Password" autocomplete="off" required autofocus />
    <button type="submit">ENTER</button>
  </form>
</body>
</html>`
}




func Argument(key string, defaults ...string) string {
	response := ""
	for _, arg := range os.Args {
		if strings.HasPrefix(arg, key+"=") {
			response = strings.SplitN(arg, "=", 2)[1]
			response = strings.Trim(response, "\"")
			return response
		}
	}
	if len(defaults) > 0 {
		return defaults[0]
	}
	return ""
}

func Write(values ...interface{}) {
	originalFlags := log.Flags()
	log.SetFlags(0)
	log.Println(values...)
	log.SetFlags(originalFlags)
}


func Listen(addr string) (net.Listener, error) {
	if strings.Contains(addr, "/") {
		if err := os.Remove(addr); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}

		listener, err := net.Listen("unix", addr)
		if err != nil {
			return nil, err
		}
		if err := os.Chmod(addr, 0660); err != nil {
			_ = listener.Close()
			return nil, err
		}
		return listener, nil
	}

	return net.Listen("tcp", addr)
}
