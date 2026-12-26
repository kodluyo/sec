# `ser` Paket Kullanım Kılavuzu (Usage)

`ser` paketi; standart kütüphane (`net/http`, `net`, `context`) üzerine kurulu, varsayılan güvenlik/zaman aşımı ayarlarıyla **TCP** veya **Unix Domain Socket** üzerinden hızlıca HTTP sunucusu başlatmanıza ve koyu temalı tek sayfa HTML hata çıktıları üretmenize yardımcı olur.

---

## Öne Çıkan Özellikler

- **TCP ve Unix Socket Desteği:** Adreste `/` varsa otomatik olarak Unix socket açar, mevcut socket dosyasını temizler ve izinlerini `0660` yapar; `/` yoksa TCP dinler.
- **Hazır Zaman Aşımı ve Boyut Ayarları:** `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` ve `MaxHeaderBytes` için makul varsayılanlar sunar.
- **Zarif Kapatma (Graceful Shutdown):** `Stop(ctx)` ile aktif istekleri bekleyerek sunucuyu kapatır; `Start()` ise `http.ErrServerClosed` hatasını normal kapanış kabul edip `nil` döndürür.
- **Tek Tahsisli Hata Sayfası (`ErrorPage`):** `strings.Builder` kapasitesini önceden hesaplayarak HTML kaçışlı (`html.EscapeString`) koyu temalı hata sayfası üretir.

---


## Hızlı Örnek

```go
package main

import (
	"fmt"
	"log"
	"net/http"

	"your-module/ser"
)

func main() {
	// TCP için ":8080", Unix socket için "/tmp/app.sock"
	srv, mux, err := ser.Listen(":8080")
	if err != nil {
		log.Fatal(err)
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Çalışıyor!")
	})

	mux.HandleFunc("/hata", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, ser.ErrorPage("404", "Sayfa bulunamadı", "Site Adı"))
	})

	log.Fatal(srv.Start())
}
