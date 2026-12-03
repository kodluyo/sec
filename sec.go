package sec

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net"
	"os"
	"strings"
)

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