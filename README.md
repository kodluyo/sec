# sec
Golang Source Library



# API Referansı


⚡sec.NewGate(path, pass string) *Gate
- path: Temel yol ("/" veya "" -> "").
- pass: Parola ("" ise giriş kapalı).
```
g := sec.NewGate("/explorer", "1453")
``` 

⚡g.Check(w http.ResponseWriter, r *http.Request)
- true: Başarısız return false ile işlemi iptal edin.
- false: Kapsam dışı veya girişli, devam edin.
```
if g.Check(w,r){
    // İşlemi iptal et, güvenli değil
    return false
}
```

⚡sec.RandomHex(byteLen int) string
```
var parola string = gate.RandomHex(14)
```

⚡sec.Argument(key,default string) string
```
port := sec.Argument("port","8080")
```

⚡sec.Write(values ...interface{}) 
```
sec.Write("Port is:", port)
```

⚡sec.Listen(addr string) (net.Listener, error)
```
socketListener := sec.Listen("/app/.socket/example.sock")
portListener   := sec.Listen("0.0.0.0:80")
```