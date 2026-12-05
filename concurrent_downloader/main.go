package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type DownloadResult struct {
	FullPath string
	Size     int64
	Duration time.Duration
}

// DownloadOutcome pairs one input URL with what happened to it.
type DownloadOutcome struct {
	URL    sourceURL
	Result DownloadResult
	Err    error
}

type sourceURL string

type targetDir string

// fileName derives a local file name from the path part of rawURL only,
// so query strings and fragments never reach the file system.
func fileName(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	base := path.Base(u.Path)
	if base == "." || base == "/" {
		return "", fmt.Errorf("no file name in url %q", rawURL)
	}

	// Localize rejects "..", and names the OS cannot represent.
	name, err := filepath.Localize(base)
	if err != nil {
		return "", fmt.Errorf("unsafe file name in url %q: %w", rawURL, err)
	}

	return name, nil
}

func download(ctx context.Context, client *http.Client, src sourceURL, dir targetDir) (result DownloadResult, err error) {
	trimmedURL := strings.TrimSpace(string(src))
	if trimmedURL == "" {
		return result, errors.New("download url not specified")
	}

	trimmedDir := strings.TrimSpace(string(dir))
	if trimmedDir == "" {
		return result, errors.New("target directory not specified")
	}

	name, err := fileName(trimmedURL)
	if err != nil {
		return result, err
	}

	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, trimmedURL, nil)
	if err != nil {
		return result, err
	}

	res, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return result, fmt.Errorf("download failed with status %s", res.Status)
	}

	// Create the file only once there is something to put in it.
	fullPath := filepath.Join(trimmedDir, name)

	file, err := os.Create(fullPath)
	if err != nil {
		return result, err
	}

	defer func() {
		err = errors.Join(err, file.Close())
		if err != nil {
			result = DownloadResult{}
			err = errors.Join(err, os.Remove(fullPath))
		}
	}()

	written, err := io.Copy(file, res.Body)
	if err != nil {
		return result, err
	}

	return DownloadResult{FullPath: fullPath, Size: written, Duration: time.Since(start)}, nil
}

// downloadAll downloads concurrently and returns one outcome per URL, in input order.
func downloadAll(ctx context.Context, client *http.Client, urls []sourceURL, dir targetDir) []DownloadOutcome {
	outcomes := make([]DownloadOutcome, len(urls))

	var wg sync.WaitGroup

	for i, u := range urls {
		wg.Go(func() {
			result, err := download(ctx, client, u, dir)
			// Each goroutine writes only its own element, so no mutex is needed.
			outcomes[i] = DownloadOutcome{URL: u, Result: result, Err: err}
		})
	}

	wg.Wait()

	return outcomes
}

func run(ctx context.Context, client *http.Client, urls []sourceURL, dir targetDir, logger *log.Logger) error {
	var errs []error

	for _, u := range urls {
		logger.Printf("downloading %s...", u)
	}

	for _, o := range downloadAll(ctx, client, urls, dir) {
		if o.Err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", o.URL, o.Err))
			continue
		}

		logger.Printf("download successful: %+v", o.Result)
	}

	logger.Print("done")

	return errors.Join(errs...)
}

// realMain owns everything that needs a defer; main owns the exit code.
func realMain() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("could not get working directory: %w", err)
	}

	client := &http.Client{Timeout: 2 * time.Minute}

	urls := []sourceURL{
		"https://file-examples.com/wp-content/storage/2017/10/file_example_JPG_1MB.jpg",
		"https://file-examples.com/wp-content/storage/2017/10/file_example_JPG_2500kB.jpg",
	}

	return run(ctx, client, urls, targetDir(wd), log.Default())
}

func main() {
	if err := realMain(); err != nil {
		log.Fatal(err)
	}
}
