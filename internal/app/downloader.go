package app

import (
	"context"
	"fmt"

	"github.com/EberRivera/mediacli/internal/downloader"
	"github.com/EberRivera/mediacli/internal/validator"
)

type DownloaderApp struct {
	engine *downloader.YtDlp
}

func NewDownloaderApp() (*DownloaderApp, error) {
	engine, err := downloader.NewYtDlp()

	if err != nil {
		return nil, err
	}

	return &DownloaderApp{
		engine: engine,
	}, nil
}

func (a *DownloaderApp) Download(
	ctx context.Context,
	videoURL string,
	opts downloader.DownloadOptions,
) error {

	cleanURL, err := validator.ValidateURL(videoURL)
	if err != nil {
		return err
	}

	fmt.Println("Validación completada.")

	return a.engine.Download(
		ctx,
		cleanURL,
		opts,
	)
}
