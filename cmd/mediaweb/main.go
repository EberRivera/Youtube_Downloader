package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/EberRivera/mediacli/internal/app"
	"github.com/EberRivera/mediacli/internal/downloader"
)

//go:embed static/index.html
var staticFiles embed.FS

type downloadRequest struct {
	URL         string `json:"url"`
	AudioOnly   bool   `json:"audioOnly"`
	AudioFormat string `json:"audioFormat"`
	Quality     string `json:"quality"`
}

type downloadResponse struct {
	OK    bool   `json:"ok"`
	Token string `json:"token,omitempty"`
	File  string `json:"file,omitempty"`
	Error string `json:"error,omitempty"`
}

type pendingDownload struct {
	dir       string
	filePath  string
	fileName  string
	createdAt time.Time
}

type downloadStore struct {
	mu    sync.Mutex
	items map[string]pendingDownload
}

func newDownloadStore() *downloadStore {
	return &downloadStore{
		items: make(map[string]pendingDownload),
	}
}

func (s *downloadStore) put(dir, filePath, fileName string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)

	s.mu.Lock()
	s.items[token] = pendingDownload{
		dir:       dir,
		filePath:  filePath,
		fileName:  fileName,
		createdAt: time.Now(),
	}
	s.mu.Unlock()

	return token, nil
}

func (s *downloadStore) take(token string) (pendingDownload, bool) {
	s.mu.Lock()
	item, ok := s.items[token]
	if ok {
		delete(s.items, token)
	}
	s.mu.Unlock()
	return item, ok
}

func (s *downloadStore) cleanupExpired(maxAge time.Duration) {
	now := time.Now()
	var expired []string

	s.mu.Lock()
	for token, item := range s.items {
		if now.Sub(item.createdAt) > maxAge {
			expired = append(expired, item.dir)
			delete(s.items, token)
		}
	}
	s.mu.Unlock()

	for _, dir := range expired {
		_ = os.RemoveAll(dir)
	}
}

func isCompletedMediaFile(name string) bool {
	if strings.HasPrefix(name, ".") {
		return false
	}
	if strings.HasSuffix(name, ".part") || strings.HasSuffix(name, ".ytdl") {
		return false
	}
	return true
}

func findDownloadedFile(dir string) (string, string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", err
	}
	for _, entry := range entries {
		if entry.IsDir() || !isCompletedMediaFile(entry.Name()) {
			continue
		}
		name := entry.Name()
		return filepath.Join(dir, name), name, nil
	}
	return "", "", fmt.Errorf("no se encontró el archivo descargado")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func newServerMux(application *app.DownloaderApp, store *downloadStore) (http.Handler, error) {
	indexHTML, err := fs.ReadFile(staticFiles, "static/index.html")
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexHTML)
	})

	mux.HandleFunc("POST /api/download", func(w http.ResponseWriter, r *http.Request) {
		var req downloadRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, downloadResponse{
				OK:    false,
				Error: "solicitud JSON inválida",
			})
			return
		}

		tmpDir, err := os.MkdirTemp("", "mediaweb-*")
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, downloadResponse{
				OK:    false,
				Error: "no se pudo crear directorio temporal",
			})
			return
		}

		err = application.Download(r.Context(), req.URL, downloader.DownloadOptions{
			OutputDir:   tmpDir,
			AudioOnly:   req.AudioOnly,
			AudioFormat: req.AudioFormat,
			Quality:     req.Quality,
		})
		if err != nil {
			_ = os.RemoveAll(tmpDir)
			writeJSON(w, http.StatusBadRequest, downloadResponse{
				OK:    false,
				Error: err.Error(),
			})
			return
		}

		filePath, fileName, err := findDownloadedFile(tmpDir)
		if err != nil {
			_ = os.RemoveAll(tmpDir)
			writeJSON(w, http.StatusInternalServerError, downloadResponse{
				OK:    false,
				Error: err.Error(),
			})
			return
		}

		token, err := store.put(tmpDir, filePath, fileName)
		if err != nil {
			_ = os.RemoveAll(tmpDir)
			writeJSON(w, http.StatusInternalServerError, downloadResponse{
				OK:    false,
				Error: "no se pudo preparar la descarga",
			})
			return
		}

		writeJSON(w, http.StatusOK, downloadResponse{
			OK:    true,
			Token: token,
			File:  fileName,
		})
	})

	mux.HandleFunc("GET /download/{token}", func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		item, ok := store.take(token)
		if !ok {
			http.NotFound(w, r)
			return
		}
		defer func() {
			_ = os.RemoveAll(item.dir)
		}()

		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", item.fileName))
		http.ServeFile(w, r, item.filePath)
	})

	return mux, nil
}

func defaultAddr() string {
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		return ":" + port
	}
	return ":8080"
}

func main() {
	addr := flag.String("addr", defaultAddr(), "Dirección y puerto del servidor web")
	flag.Parse()

	application, err := app.NewDownloaderApp()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	store := newDownloadStore()
	handler, err := newServerMux(application, store)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error cargando interfaz web:", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:    *addr,
		Handler: handler,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				store.cleanupExpired(5 * time.Minute)
			}
		}
	}()

	go func() {
		<-ctx.Done()
		store.cleanupExpired(0)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	displayAddr := *addr
	if strings.HasPrefix(displayAddr, ":") {
		displayAddr = "localhost" + displayAddr
	}
	fmt.Printf("MediaCLI Web disponible en http://%s\n", displayAddr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, "Error del servidor:", err)
		os.Exit(1)
	}
}
