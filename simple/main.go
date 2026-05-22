package main

import (
	"crypto/tls"
	"embed"
	"fmt"
	"io"
	"log"
	"media_streaming/certificates"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var videoDir = os.Getenv("VID_DIR")

//go:embed static
var embeddedStats embed.FS

func main() {
	// Create videos directory if it doesn't exist
	os.MkdirAll(videoDir, 0755)

	mux := http.NewServeMux()

	mux.HandleFunc("/player/", playerHandler)

	// Video streaming endpoint
	mux.HandleFunc("/video/", videoStreamHandler)

	// Optional: List available videos
	mux.HandleFunc("/", listVideos)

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

func playerHandler(w http.ResponseWriter, r *http.Request) {
	video := r.URL.Query().Get("v")
	if video == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	file, err := embeddedStats.Open("static/index.html")
	if err != nil {
		return
	}

	io.Copy(w, file)
}

// Simple & Clean Video Stream Handler for Modern Browsers
func videoStreamHandler(w http.ResponseWriter, r *http.Request) {
	videoName := strings.TrimPrefix(r.URL.Path, "/video/")
	fullPath := filepath.Join(videoDir, filepath.Clean(videoName))

	if strings.Contains(videoName, "..") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	file, err := os.Open(fullPath)
	if err != nil {
		http.Error(w, "Video not found", http.StatusNotFound)
		return
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	fileSize := stat.Size()
	contentType := getContentType(videoName)

	// Essential headers
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Disposition", "inline; filename="+videoName)
	w.Header().Set("Cache-Control", "public, max-age=2592000")

	rangeHeader := r.Header.Get("Range")
	log.Printf("📡 Range: '%s' | UA: %s", rangeHeader, r.UserAgent())

	// No Range header → serve full file
	if rangeHeader == "" {
		w.Header().Set("Content-Length", strconv.FormatInt(fileSize, 10))
		w.WriteHeader(http.StatusOK)
		io.CopyN(w, file, fileSize)
		return
	}

	// Handle Range request
	start, end, err := parseRange(rangeHeader, fileSize)
	if err != nil {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", fileSize))
		http.Error(w, "Invalid Range", http.StatusRequestedRangeNotSatisfiable)
		return
	}

	// Seek to start position
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		http.Error(w, "Seek error", http.StatusInternalServerError)
		return
	}

	contentLength := end - start + 1

	w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
	w.Header().Set("Content-Length", strconv.FormatInt(contentLength, 10))
	w.WriteHeader(http.StatusPartialContent)

	// Stream the requested range
	io.CopyN(w, file, contentLength)
}

// Simple parseRange for modern browsers
func parseRange(rangeHeader string, fileSize int64) (start, end int64, err error) {
	// Remove "bytes=" prefix
	rangeStr := strings.TrimPrefix(rangeHeader, "bytes=")
	rangeStr = strings.TrimSpace(rangeStr)

	parts := strings.Split(rangeStr, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid range format")
	}

	// Parse start
	start, _ = strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
	if start < 0 {
		start = 0
	}

	// Parse end
	if parts[1] == "" {
		// Open range like "bytes=0-" or "bytes=5000000-"
		end = fileSize - 1
	} else {
		end, _ = strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if end >= fileSize || end < start {
			end = fileSize - 1
		}
	}

	if start >= fileSize {
		return 0, 0, fmt.Errorf("start beyond file size")
	}

	// Optional: Limit maximum chunk size for stability (modern browsers handle this well)
	const maxChunkSize = 8 * 1024 * 1024 // 8MB
	if end-start+1 > maxChunkSize {
		end = start + maxChunkSize - 1
	}

	return start, end, nil
}

// Simple content type detection
func getContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".ogg":
		return "video/ogg"
	case ".mov":
		return "video/quicktime"
	case ".mkv":
		return "video/x-matroska"
	default:
		return "application/octet-stream"
	}
}

func listVideos(w http.ResponseWriter, r *http.Request) {
	files, err := os.ReadDir(videoDir)
	if err != nil {
		http.Error(w, "Cannot read video directory", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintln(w, "<h1>Available Videos</h1><ul>")
	for _, f := range files {
		if !f.IsDir() {
			name := f.Name()
			fmt.Fprintf(w, `<li><a href="/player?v=%s">%s</a></li>`, name, name)
		}
	}
	fmt.Fprintln(w, "</ul>")
}
