package downloader

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBuildArgs(t *testing.T) {
	url := "https://www.youtube.com/watch?v=dQw4w9WgXcQ"

	t.Run("best quality with ffmpeg", func(t *testing.T) {
		y := &YtDlp{binary: "yt-dlp", hasFFmpeg: true}
		args, err := y.buildArgs(url, DownloadOptions{
			OutputDir: "./downloads",
			Quality:   "best",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !slices.Contains(args, "bv*+ba/b") {
			t.Fatalf("expected bv*+ba/b in %v", args)
		}
		if !slices.Contains(args, "mp4") {
			t.Fatalf("expected mp4 merge format in %v", args)
		}
	})

	t.Run("specific resolution 720p with ffmpeg", func(t *testing.T) {
		y := &YtDlp{binary: "yt-dlp", hasFFmpeg: true}
		args, err := y.buildArgs(url, DownloadOptions{
			OutputDir: "./downloads",
			Quality:   "720p",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !slices.Contains(args, "bv*[height<=720]+ba/b[height<=720]/b") {
			t.Fatalf("unexpected format args: %v", args)
		}
	})

	t.Run("audio only mp3 with ffmpeg", func(t *testing.T) {
		y := &YtDlp{binary: "yt-dlp", hasFFmpeg: true}
		args, err := y.buildArgs(url, DownloadOptions{
			OutputDir: "./downloads",
			AudioOnly: true,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !slices.Contains(args, "--extract-audio") || !slices.Contains(args, "mp3") {
			t.Fatalf("expected extract-audio mp3 in %v", args)
		}
	})

	t.Run("invalid quality returns error", func(t *testing.T) {
		y := &YtDlp{binary: "yt-dlp", hasFFmpeg: true}
		_, err := y.buildArgs(url, DownloadOptions{
			OutputDir: "./downloads",
			Quality:   "999",
		})
		if err == nil {
			t.Fatal("expected error for invalid quality, got nil")
		}
	})

	t.Run("invalid audio format returns error", func(t *testing.T) {
		y := &YtDlp{binary: "yt-dlp", hasFFmpeg: true}
		_, err := y.buildArgs(url, DownloadOptions{
			OutputDir:   "./downloads",
			AudioOnly:   true,
			AudioFormat: "aac",
		})
		if err == nil {
			t.Fatal("expected error for invalid audio format, got nil")
		}
	})
}

func TestExtractYtDlpError(t *testing.T) {
	stderr := "WARNING: something\nERROR: [youtube] abc: Sign in to confirm you're not a bot\n"
	got := extractYtDlpError(stderr)
	want := "[youtube] abc: Sign in to confirm you're not a bot"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBuildArgsWithCookies(t *testing.T) {
	y := &YtDlp{binary: "yt-dlp", hasFFmpeg: true}
	args, err := y.buildArgs("https://www.youtube.com/watch?v=dQw4w9WgXcQ", DownloadOptions{
		OutputDir:   "./downloads",
		Quality:     "720",
		CookiesFile: "/tmp/cookies.txt",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	idx := slices.Index(args, "--cookies")
	if idx == -1 || idx+1 >= len(args) || args[idx+1] != "/tmp/cookies.txt" {
		t.Fatalf("expected --cookies /tmp/cookies.txt in %v", args)
	}
}

func TestPrepareTempCookiesFileFromEnv(t *testing.T) {
	t.Setenv("YTDLP_COOKIES", "# Netscape HTTP Cookie File\n.youtube.com\tTRUE\t/\tTRUE\t0\tTEST\t123")
	t.Setenv("YTDLP_COOKIES_FILE", "")

	path, cleanup, err := prepareTempCookiesFile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path == "" {
		t.Fatal("expected non-empty temp cookies path")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed reading temp cookies: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("expected non-empty temp cookies file")
	}
	cleanup()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected temp cookies file to be removed after cleanup")
	}

	t.Run("from YTDLP_COOKIES_FILE", func(t *testing.T) {
		t.Setenv("YTDLP_COOKIES", "")
		src := filepath.Join(t.TempDir(), "cookies.txt")
		if err := os.WriteFile(src, []byte("cookie-data"), 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("YTDLP_COOKIES_FILE", src)

		p, clean, err := prepareTempCookiesFile()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		defer clean()
		if p == "" || p == src {
			t.Fatalf("expected a temporary copy of cookies file, got %q", p)
		}
	})
}
