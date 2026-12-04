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

	url := url("https://file-examples.com/storage/fe8569302a6b132fea0373b/2017/10/file_example_JPG_100kB.jpg")
	result, err := download(url, targetDir(wd))

	if err != nil {
		log.Fatal("%w", err)
	}

	log.Printf("download successful: %+v", result)
}
