# `ser` Paket Kullanım Kılavuzu (Usage)

`ser` paketi; standart kütüphane (`net/http`, `net`, `context`) üzerine kurulu, varsayılan güvenlik/zaman aşımı ayarlarıyla **TCP** veya **Unix Domain Socket** üzerinden hızlıca HTTP sunucusu başlatmanıza ve koyu temalı tek sayfa HTML hata çıktıları üretmenize yardımcı olur.

---

## Öne Çıkan Özellikler

- **TCP ve Unix Socket Desteği:** Adreste `/` varsa otomatik olarak Unix socket açar, mevcut socket dosyasını temizler ve izinlerini `0660` yapar; `/` yoksa TCP dinler.
- **Hazır Zaman Aşımı ve Boyut Ayarları:** `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` ve `MaxHeaderBytes` için makul varsayılanlar sunar.
- **Zarif Kapatma (Graceful Shutdown):** `Stop(ctx)` ile aktif istekleri bekleyerek sunucuyu kapatır; `Start()` ise `http.ErrServerClosed` hatasını normal kapanış kabul edip `nil` döndürür.
- **Tek Tahsisli Hata Sayfası (`ErrorPage`):** `strings.Builder` kapasitesini önceden hesaplayarak HTML kaçışlı (`html.EscapeString`) koyu temalı hata sayfası üretir.

---

## Temel Kullanım (TCP Sunucusu ve Graceful Shutdown)

```go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"your-module/ser"
)

func main() {
	srv, mux, err := ser.Listen(":8080")
	if err != nil {
		log.Fatal(err)
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Merhaba dünya!")
	})

	mux.HandleFunc("/bulunamadi", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, ser.ErrorPage("404", "Aradığınız sayfa bulunamadı", "ser.local"))
	})

	// Sunucuyu arka planda başlat
	errCh := make(chan error, 1)
	go func() {
		log.Printf("Sunucu dinleniyor: %s (%s)", srv.Addr().String(), srv.Addr().Network())
		errCh <- srv.Start()
	}()

	// SIGINT / SIGTERM sinyallerini bekle
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("Sunucu hatası: %v", err)
		}
	case <-ctx.Done():
		log.Println("Kapatma sinyali alındı, sunucu kapatılıyor...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Stop(shutdownCtx); err != nil {
			log.Fatalf("Zorunlu kapatma hatası: %v", err)
		}
		log.Println("Sunucu temiz bir şekilde kapatıldı.")
	}
}
