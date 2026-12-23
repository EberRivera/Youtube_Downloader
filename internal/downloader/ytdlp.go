
package downloader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type DownloadOptions struct {
	OutputDir   string
	AudioOnly   bool
	AudioFormat string
	Quality     string
	CookiesFile string
}

var validQualities = map[string]bool{
	"":     true,
	"best": true,
	"2160": true,
	"1440": true,
	"1080": true,
	"720":  true,
	"480":  true,
	"360":  true,
}

var validAudioFormats = map[string]bool{
	"":     true,
	"mp3":  true,
	"m4a":  true,
	"opus": true,
	"wav":  true,
	"flac": true,
}

type YtDlp struct {
	binary    string
	hasFFmpeg bool
}

func NewYtDlp() (*YtDlp, error) {
	binary, err := exec.LookPath("yt-dlp")

	if err != nil {
		return nil, fmt.Errorf(
			"yt-dlp no está instalado o no está en PATH",
		)
	}

	_, ffmpegErr := exec.LookPath("ffmpeg")

	return &YtDlp{
		binary:    binary,
		hasFFmpeg: ffmpegErr == nil,
	}, nil
}

func normalizeQuality(q string) (string, error) {
	q = strings.TrimSpace(strings.ToLower(q))
	q = strings.TrimSuffix(q, "p")
	if !validQualities[q] {
		return "", fmt.Errorf("calidad no válida %q (usa: best, 2160, 1440, 1080, 720, 480, 360)", q)
	}
	return q, nil
}

func normalizeAudioFormat(f string) (string, error) {
	f = strings.TrimSpace(strings.ToLower(f))
	if !validAudioFormats[f] {
		return "", fmt.Errorf("formato de audio no válido %q (usa: mp3, m4a, opus, wav, flac)", f)
	}
	if f == "" {
		return "mp3", nil
	}
	return f, nil
}

func (y *YtDlp) buildArgs(videoURL string, opts DownloadOptions) ([]string, error) {
	outputTemplate := filepath.Join(
		opts.OutputDir,
		"%(title).100s [%(id)s].%(ext)s",
	)

	args := []string{
		"--no-playlist",
	}

	if opts.CookiesFile != "" {
		args = append(args, "--cookies", opts.CookiesFile)
	}

	if opts.AudioOnly {
		audioFormat, err := normalizeAudioFormat(opts.AudioFormat)
		if err != nil {
			return nil, err
		}
		if y.hasFFmpeg {
			args = append(args,
				"--extract-audio",
				"--audio-format", audioFormat,
				"--audio-quality", "0",
			)
		} else {
			fmt.Fprintln(os.Stderr, "Aviso: ffmpeg no encontrado; descargando el mejor audio nativo sin convertir.")
			args = append(args, "--format", "ba/b")
		}
	} else {
		quality, err := normalizeQuality(opts.Quality)
		if err != nil {
			return nil, err
		}
		if quality == "" || quality == "best" {
			if y.hasFFmpeg {
				args = append(args,
					"--format", "bv*+ba/b",
					"--merge-output-format", "mp4",
				)
			} else {
				fmt.Fprintln(os.Stderr, "Aviso: ffmpeg no encontrado; descargando formato único sin combinar pistas.")
				args = append(args, "--format", "b")
			}
		} else {
			if y.hasFFmpeg {
				formatSelector := fmt.Sprintf("bv*[height<=%s]+ba/b[height<=%s]/b", quality, quality)
				args = append(args,
					"--format", formatSelector,
					"--merge-output-format", "mp4",
				)
			} else {
				fmt.Fprintln(os.Stderr, "Aviso: ffmpeg no encontrado; descargando formato único sin combinar pistas.")
				formatSelector := fmt.Sprintf("b[height<=%s]/b", quality)
				args = append(args, "--format", formatSelector)
			}
		}
	}

	args = append(args,
		"--output", outputTemplate,
		"--",
		videoURL,
	)

	return args, nil
}

func prepareTempCookiesFile() (string, func(), error) {
	noop := func() {}
	var content []byte

	if raw := strings.TrimSpace(os.Getenv("YTDLP_COOKIES")); raw != "" {
		content = []byte(raw + "\n")
	} else {
		path := strings.TrimSpace(os.Getenv("YTDLP_COOKIES_FILE"))
		if path == "" {
			if _, err := os.Stat("/etc/secrets/cookies.txt"); err == nil {
				path = "/etc/secrets/cookies.txt"
			}
		}
		if path != "" {
			data, err := os.ReadFile(path)
			if err != nil {
				return "", noop, fmt.Errorf("no se pudo leer el archivo de cookies (%s): %w", path, err)
			}
			content = data
		}
	}

	if len(content) == 0 {
		return "", noop, nil
	}

	tmpFile, err := os.CreateTemp("", "ytdlp-cookies-*.txt")
	if err != nil {
		return "", noop, fmt.Errorf("no se pudo crear archivo temporal de cookies: %w", err)
	}
	tmpPath := tmpFile.Name()
	if _, err := tmpFile.Write(content); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
		return "", noop, fmt.Errorf("no se pudo escribir cookies temporales: %w", err)
	}
	_ = tmpFile.Close()

	return tmpPath, func() { _ = os.Remove(tmpPath) }, nil
}

func (y *YtDlp) Download(
	ctx context.Context,
	videoURL string,
	opts DownloadOptions,
) error {

	if err := os.MkdirAll(opts.OutputDir, 0755); err != nil {
		return fmt.Errorf("no se pudo crear el directorio: %w", err)
	}

	if opts.CookiesFile == "" {
		cookiesPath, cleanup, err := prepareTempCookiesFile()
		if err != nil {
			return err
		}
		defer cleanup()
		opts.CookiesFile = cookiesPath
	}

	args, err := y.buildArgs(videoURL, opts)
	if err != nil {
		return err
	}

	cmd := exec.CommandContext(
		ctx,
		y.binary,
		args...,
	)

	var stderrBuf bytes.Buffer
	cmd.Stdout = os.Stdout
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)

	fmt.Println("Iniciando descarga...")

	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return fmt.Errorf("descarga cancelada por el usuario")
		}
		if detail := extractYtDlpError(stderrBuf.String()); detail != "" {
			return fmt.Errorf("falló la descarga: %s", detail)
		}
		return fmt.Errorf("falló la descarga: %w", err)
	}

	fmt.Println("Descarga finalizada.")

	return nil
}

func extractYtDlpError(stderr string) string {
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "ERROR:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "ERROR:"))
		}
	}
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); line != "" {
			return line
		}
	}
	return ""
}
