package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestWebServerDirectDownload(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "mediaweb-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	sampleFile := filepath.Join(tmpDir, "video [123].mp4")
	if err := os.WriteFile(sampleFile, []byte("fake-mp4"), 0644); err != nil {
		t.Fatalf("failed writing sample file: %v", err)
	}

	store := newDownloadStore()
	token, err := store.put(tmpDir, sampleFile, "video [123].mp4")
	if err != nil {
		t.Fatalf("store.put failed: %v", err)
	}

	mux, err := newServerMux(nil, store)
	if err != nil {
		t.Fatalf("newServerMux failed: %v", err)
	}

	t.Run("GET / serves HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("GET /download/{token} streams file and removes temp dir", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/download/"+token, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		if rec.Body.String() != "fake-mp4" {
			t.Fatalf("unexpected body: %q", rec.Body.String())
		}
		if cd := rec.Header().Get("Content-Disposition"); cd == "" {
			t.Fatal("expected Content-Disposition header")
		}
		if _, err := os.Stat(tmpDir); !os.IsNotExist(err) {
			t.Fatalf("expected temp dir %q to be deleted after download", tmpDir)
		}
	})

	t.Run("GET /download/{token} second time returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/download/"+token, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
	})
}
