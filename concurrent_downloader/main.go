package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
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

type url string

type targetDir string

func download(url url, targetDir targetDir) (result DownloadResult, err error) {
	trimmedUrl := strings.TrimSpace(string(url))

	if trimmedUrl == "" {
		return result, errors.New("download url not specified")
	}

	trimmedTargetDir := strings.TrimSpace(string(targetDir))

	if trimmedTargetDir == "" {
		return result, errors.New("target directory not specified")
	}

	localFileName := filepath.Base(trimmedUrl)
	fullPath := filepath.Join(string(targetDir), localFileName)

	file, err := os.Create(fullPath)

	if err != nil {
		return result, err
	}

	defer func() {
		err = errors.Join(err, file.Close())

		if err != nil {
			err = errors.Join(err, os.Remove(fullPath))
		}
	}()

	log.Printf("downloading %s...", trimmedUrl)
	start := time.Now()

	res, err := http.Get(trimmedUrl)

	if err != nil {
		return result, err
	}

	defer func() {
		err = errors.Join(err, res.Body.Close())
	}()

	if res.StatusCode != http.StatusOK {
		return result, fmt.Errorf("download failed with status %s", res.Status)
	}

	duration := time.Since(start)

	written, err := io.Copy(file, res.Body)

	if err != nil {
		return result, err
	}

	return DownloadResult{
		FullPath: fullPath,
		Duration: duration,
		Size:     written,
	}, nil
}

func main() {
	wd, err := os.Getwd()

	if err != nil {
		log.Fatal("could not get working directory %w", err)
	}

	urls := []url{url("https://file-examples.com/wp-content/storage/2017/10/file_example_JPG_1MB.jpg"),
		url("https://file-examples.com/wp-content/storage/2017/10/file_example_JPG_2500kB.jpg")}

	var wg sync.WaitGroup

	for _, u := range urls {
		wg.Go(func() {
			result, err := download(u, targetDir(wd))

			if err != nil {
				log.Print(fmt.Errorf("%w", err))
				return
			}

			log.Printf("download successful: %+v", result)
		})
	}

	wg.Wait()

	log.Printf("done")
}
