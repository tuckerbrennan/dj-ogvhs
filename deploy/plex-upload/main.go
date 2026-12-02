package main

import (
	_ "embed"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

//go:embed index.html
var uploadPage []byte

const defaultLimit int64 = 10_000_000_000
const publicOrigin = "https://upload.ogvhs.com"

func main() {
	directory := os.Getenv("PLEX_MEDIA_DIR")
	info, err := os.Stat(directory)
	if !filepath.IsAbs(directory) || err != nil || !info.IsDir() {
		log.Fatal("PLEX_MEDIA_DIR must point to an existing absolute directory in the Plex library")
	}
	limit := defaultLimit
	if setting := os.Getenv("UPLOAD_LIMIT_BYTES"); setting != "" {
		limit, err = strconv.ParseInt(setting, 10, 64)
		if err != nil || limit <= 0 {
			log.Fatal("UPLOAD_LIMIT_BYTES must be a positive integer")
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(uploadPage)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Method not allowed.", http.StatusMethodNotAllowed)
			return
		}
		if r.Header.Get("Origin") != publicOrigin {
			http.Error(w, "Upload requests must come from the upload page.", http.StatusForbidden)
			return
		}
		saveUpload(w, r, directory, limit)
	})
	server := &http.Server{
		Addr:              "127.0.0.1:9080",
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       8 * time.Hour,
		IdleTimeout:       time.Minute,
	}
	log.Fatal(server.ListenAndServe())
}

func saveUpload(w http.ResponseWriter, r *http.Request, directory string, limit int64) {
	name := r.Header.Get("X-Upload-Filename")
	decoded, err := url.PathUnescape(name)
	if err != nil || !validFilename(decoded) {
		http.Error(w, "Invalid filename.", http.StatusBadRequest)
		return
	}
	if r.ContentLength > limit {
		http.Error(w, "File exceeds the upload limit.", http.StatusRequestEntityTooLarge)
		return
	}
	file, err := os.CreateTemp(directory, ".upload-*.part")
	if err != nil {
		storageError(w, err)
		return
	}
	defer os.Remove(file.Name())
	defer file.Close()

	size, err := io.Copy(file, http.MaxBytesReader(w, r.Body, limit))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "File exceeds the upload limit.", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		storageError(w, err)
		return
	}
	if size == 0 {
		http.Error(w, "Choose a nonempty file.", http.StatusBadRequest)
		return
	}
	if err := file.Chmod(0640); err != nil {
		storageError(w, err)
		return
	}
	if err := file.Close(); err != nil {
		storageError(w, err)
		return
	}
	if err := os.Link(file.Name(), filepath.Join(directory, decoded)); errors.Is(err, os.ErrExist) {
		http.Error(w, "A file with that name already exists.", http.StatusConflict)
		return
	} else if err != nil {
		storageError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func validFilename(name string) bool {
	return name != "" && len(name) <= 255 && !strings.HasPrefix(name, ".") &&
		!strings.ContainsAny(name, "/\\") && strings.IndexFunc(name, unicode.IsControl) == -1
}

func storageError(w http.ResponseWriter, err error) {
	log.Printf("upload failed: %v", err)
	http.Error(w, "The server could not save this upload.", http.StatusInternalServerError)
}
