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

func download(url, localPath string) (err error) {
	trimmedUrl := strings.TrimSpace(url)

	if trimmedUrl == "" {
		return errors.New("download url not specified")
	}

	trimmedLocalPath := strings.TrimSpace(localPath)

	if trimmedLocalPath == "" {
		return errors.New("local path not specified")
	}

	file, err := os.Create(localPath)

	if err != nil {
		return err
	}

	defer func() {
		err = errors.Join(err, file.Close())
	}()

	log.Printf("downloading %s...", trimmedUrl)
	start := time.Now()

	res, err := http.Get(trimmedUrl)

	if err != nil {
		return err
	}

	defer func() {
		err = errors.Join(err, res.Body.Close())
	}()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status %s", res.Status)
	}

	log.Printf("download of %s was successful and took %s", trimmedUrl, time.Since(start))

	written, err := io.Copy(file, res.Body)

	if err != nil {
		return err
	}

	log.Printf("wrote %d bytes to %s", written, trimmedLocalPath)

	return nil
}

func main() {
	wd, err := os.Getwd()

	if err != nil {
		log.Fatal("could not get working directory %w", err)
	}

	url := "https://file-examples.com/storage/fe8569302a6b132fea0373b/2017/10/file_example_JPG_100kB.jpg"
	err = download(url, filepath.Join(wd, filepath.Base(url)))

	if err != nil {
		log.Fatal("%w", err)
	}
}
