package main

import (
	"crypto/tls"
	"embed"
	"io"
	"io/fs"
	"log"
	"media_streaming/certificates"
	"net/http"
	"os"
	"path/filepath"
)

var videoDir = os.Getenv("VID_DIR")

//go:embed static
var embeddedStats embed.FS

func main() {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(embeddedStats, "static")

	mux.Handle("/", http.FileServerFS(sub))

	mux.HandleFunc("/video/{slug}", func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Clean(r.PathValue("slug"))

		fullPath := filepath.Join(videoDir, path)

		switch filepath.Ext(fullPath) {
		case ".m3u8":
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		case ".ts":
			w.Header().Set("Content-Type", "video/mp2t")
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Range")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")

		file, err := os.Open(fullPath)
		if err != nil {
			http.Error(w, "file error", 500)
			return
		}
		defer file.Close()

		io.Copy(w, file)
	})

	certPEM, err := certificates.FS.ReadFile("localhost.crt")
	if err != nil {
		log.Fatal(err)
	}

	keyPEM, err := certificates.FS.ReadFile("localhost.key")
	if err != nil {
		log.Fatal(err)
	}

	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		log.Fatal(err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
	}

	server := &http.Server{
		Addr:      ":8080",
		TLSConfig: tlsConfig,
		Handler:   mux,
	}

	log.Println("HTTPS server running on :8080")

	// empty cert/key paths because already inside TLSConfig
	log.Fatal(server.ListenAndServeTLS("", ""))
}
