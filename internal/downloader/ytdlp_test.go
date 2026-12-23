package downloader

import (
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
