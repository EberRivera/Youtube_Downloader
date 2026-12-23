package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/EberRivera/mediacli/internal/app"
	"github.com/EberRivera/mediacli/internal/downloader"
)

func promptDownloadOptions(audioFormat string) (bool, string) {
	fmt.Println("¿Qué deseas descargar?")
	fmt.Println("  1) Mejor calidad disponible (Video + Audio)")
	fmt.Println("  2) 1080p (Full HD)")
	fmt.Println("  3) 720p (HD)")
	fmt.Println("  4) 480p (SD)")
	fmt.Println("  5) 360p (Baja)")
	fmt.Printf("  6) Solo audio (%s)\n", strings.ToUpper(audioFormat))
	fmt.Print("Elige una opción [1-6] (Enter = 1): ")

	reader := bufio.NewReader(os.Stdin)
	choice, err := reader.ReadString('\n')
	if err != nil && len(choice) == 0 {
		return false, "best"
	}

	switch strings.TrimSpace(choice) {
	case "", "1":
		return false, "best"
	case "2":
		return false, "1080"
	case "3":
		return false, "720"
	case "4":
		return false, "480"
	case "5":
		return false, "360"
	case "6":
		return true, ""
	default:
		fmt.Fprintln(os.Stderr, "Opción no reconocida; usando mejor calidad disponible.")
		return false, "best"
	}
}

func main() {
	videoURL := flag.String(
		"url",
		"",
		"URL del contenido multimedia",
	)

	outputDir := flag.String(
		"out",
		"./downloads",
		"Directorio de salida",
	)

	audioOnly := flag.Bool(
		"audio",
		false,
		"Descargar solo audio",
	)

	audioFormat := flag.String(
		"audio-format",
		"mp3",
		"Formato de audio cuando se usa -audio (mp3, m4a, opus, wav, flac)",
	)

	quality := flag.String(
		"quality",
		"",
		"Resolución máxima del video (best, 2160, 1440, 1080, 720, 480, 360)",
	)

	flag.Parse()

	targetURL := *videoURL
	if targetURL == "" && flag.NArg() > 0 {
		targetURL = flag.Arg(0)
	}

	if targetURL == "" {
		fmt.Fprintln(os.Stderr, "MediaCLI - Multimedia Downloader")
		fmt.Fprintln(os.Stderr)
		flag.Usage()
		os.Exit(1)
	}

	selectedAudio := *audioOnly
	selectedQuality := *quality

	if !selectedAudio && selectedQuality == "" {
		selectedAudio, selectedQuality = promptDownloadOptions(*audioFormat)
	}

	application, err := app.NewDownloaderApp()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	err = application.Download(
		ctx,
		targetURL,
		downloader.DownloadOptions{
			OutputDir:   *outputDir,
			AudioOnly:   selectedAudio,
			AudioFormat: *audioFormat,
			Quality:     selectedQuality,
		},
	)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
