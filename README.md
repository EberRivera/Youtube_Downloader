# MediaCLI

Descargador multimedia en Go usando `yt-dlp` y `ffmpeg`, disponible como **CLI** y como **aplicación web local** con descarga directa en el navegador.

## Requisitos

- [Go](https://go.dev/) 1.22+
- [yt-dlp](https://github.com/yt-dlp/yt-dlp) en tu `PATH`
- [ffmpeg](https://ffmpeg.org/) en tu `PATH` (necesario para combinar pistas de alta calidad y convertir audio)

## Uso por CLI (`mediacli`)

Modo interactivo (muestra menú para elegir resolución o solo audio):

```bash
go run ./cmd/mediacli "https://www.youtube.com/watch?v=..."
```

Modo directo con flags:

```bash
# Video en resolución máxima 720p
go run ./cmd/mediacli -quality 720 -out ./downloads "https://www.youtube.com/watch?v=..."

# Solo audio en MP3 (también soporta m4a, opus, wav, flac)
go run ./cmd/mediacli -audio -audio-format mp3 "https://www.youtube.com/watch?v=..."
```

## Uso por Web (`mediaweb`)

Inicia el servidor local y abre `http://localhost:8080`:

```bash
go run ./cmd/mediaweb
```

Las descargas se envían directamente al navegador usando archivos temporales del sistema que se eliminan automáticamente al terminar.

## Pruebas

```bash
go test ./...
```
