package main

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const body = "fake jpeg bytes"

func fakeFiles(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/files/a.jpg", "/files/b.jpg":
		io.WriteString(w, body)
	case "/files/truncated.jpg":
		// Promise more than is sent, so the client's io.Copy fails mid-body.
		w.Header().Set("Content-Length", "1000")
		io.WriteString(w, body)
	default:
		http.NotFound(w, r)
	}
}

func assertEmptyDir(t *testing.T, dir string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%q) error: %v", dir, err)
	}
	if len(entries) != 0 {
		t.Errorf("ReadDir(%q) = %v; want empty", dir, entries)
	}
}

func TestDownload(t *testing.T) {
	tests := []struct {
		name     string
		url      sourceURL
		wantFile string // empty means an error is expected
		wantErr  string
	}{
		{name: "success", url: "http://example.com/files/a.jpg", wantFile: "a.jpg"},
		{name: "query string ignored", url: "http://example.com/files/a.jpg?sig=x/y&v=2", wantFile: "a.jpg"},
		{name: "surrounding spaces", url: "  http://example.com/files/a.jpg ", wantFile: "a.jpg"},
		{name: "not found", url: "http://example.com/files/missing.jpg", wantErr: "404 Not Found"},
		{name: "truncated body", url: "http://example.com/files/truncated.jpg", wantErr: "unexpected EOF"},
		{name: "empty url", url: "", wantErr: "url not specified"},
		{name: "blank url", url: "   ", wantErr: "url not specified"},
		{name: "no file name", url: "http://example.com/", wantErr: "no file name"},
		{name: "dot dot", url: "http://example.com/files/..", wantErr: "unsafe file name"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewTestServer(t, http.HandlerFunc(fakeFiles))
			dir := t.TempDir()

			got, err := download(t.Context(), srv.Client(), tt.url, targetDir(dir))

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("download(%q) error = %v; want containing %q", tt.url, err, tt.wantErr)
				}
				if got != (DownloadResult{}) {
					t.Errorf("download(%q) = %+v; want zero value", tt.url, got)
				}
				assertEmptyDir(t, dir)
				return
			}

			if err != nil {
				t.Fatalf("download(%q) unexpected error: %v", tt.url, err)
			}
			if want := filepath.Join(dir, tt.wantFile); got.FullPath != want {
				t.Errorf("FullPath = %q; want %q", got.FullPath, want)
			}
			if got.Size != int64(len(body)) {
				t.Errorf("Size = %d; want %d", got.Size, len(body))
			}
			content, err := os.ReadFile(got.FullPath)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			if string(content) != body {
				t.Errorf("content = %q; want %q", content, body)
			}
		})
	}
}

// The classic loopback server: real TCP, closed by the caller.
func TestDownloadLoopbackServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(fakeFiles))
	defer srv.Close()

	_, err := download(t.Context(), srv.Client(), sourceURL(srv.URL+"/files/a.jpg"), targetDir(t.TempDir()))
	if err != nil {
		t.Fatalf("download unexpected error: %v", err)
	}
}

// roundTripFunc lets a plain function satisfy http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDownloadTransportError(t *testing.T) {
	wantErr := errors.New("network down")
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, wantErr
	})}
	dir := t.TempDir()

	_, err := download(t.Context(), client, "http://example.com/a.jpg", targetDir(dir))

	if !errors.Is(err, wantErr) {
		t.Errorf("download error = %v; want %v", err, wantErr)
	}
	assertEmptyDir(t, dir)
}

// The server stalls mid-body; synctest's fake clock makes the hour pass instantly.
func TestDownloadDeadlineMidBody(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, "partial")
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		}))
		dir := t.TempDir()
		ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
		defer cancel()

		_, err := download(ctx, srv.Client(), "http://example.com/a.jpg", targetDir(dir))

		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("download error = %v; want %v", err, context.DeadlineExceeded)
		}
		assertEmptyDir(t, dir)
	})
}

func TestDownloadAll(t *testing.T) {
	srv := httptest.NewTestServer(t, http.HandlerFunc(fakeFiles))
	dir := t.TempDir()
	urls := []sourceURL{
		"http://example.com/files/a.jpg",
		"http://example.com/files/missing.jpg",
		"http://example.com/files/b.jpg",
	}

	got := downloadAll(t.Context(), srv.Client(), urls, targetDir(dir))

	if len(got) != len(urls) {
		t.Fatalf("len = %d; want %d", len(got), len(urls))
	}
	for i, wantErr := range []bool{false, true, false} {
		if got[i].URL != urls[i] {
			t.Errorf("got[%d].URL = %q; want %q", i, got[i].URL, urls[i])
		}
		if (got[i].Err != nil) != wantErr {
			t.Errorf("got[%d].Err = %v; want error: %t", i, got[i].Err, wantErr)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "missing.jpg")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Stat(missing.jpg) error = %v; want not exist", err)
	}
}

func TestRunReportsFailures(t *testing.T) {
	srv := httptest.NewTestServer(t, http.HandlerFunc(fakeFiles))
	logger := log.New(t.Output(), "", 0)

	err := run(t.Context(), srv.Client(), []sourceURL{"http://example.com/nope.jpg"}, targetDir(t.TempDir()), logger)

	if err == nil || !strings.Contains(err.Error(), "nope.jpg") {
		t.Errorf("run error = %v; want mention of nope.jpg", err)
	}
}
