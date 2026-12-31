package nutstore

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUploadToFolder(t *testing.T) {
	var calls []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "test@example.com" || pass != "fixture" {
			t.Error("missing credentials")
			w.WriteHeader(401)
			return
		}
		calls = append(calls, r.Method+" "+r.URL.EscapedPath())
		if r.Method == "PROPFIND" {
			if r.Header.Get("Depth") != "0" {
				t.Error("depth")
			}
			w.WriteHeader(207)
			return
		}
		data, _ := io.ReadAll(r.Body)
		if string(data) != "book" {
			t.Errorf("body %q", data)
		}
		w.WriteHeader(201)
	}))
	defer server.Close()
	source := filepath.Join(t.TempDir(), "a book.epub")
	if err := os.WriteFile(source, []byte("book"), 0600); err != nil {
		t.Fatal(err)
	}
	client := Client{Email: "test@example.com", Password: "fixture", HTTP: server.Client(), Base: server.URL + "/dav/"}
	if err := client.Upload(context.Background(), "/My Books/小说", source); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[0] != "PROPFIND /dav/My%20Books/%E5%B0%8F%E8%AF%B4/" || calls[1] != "PUT /dav/My%20Books/%E5%B0%8F%E8%AF%B4/a%20book.epub" {
		t.Fatalf("requests: %v", calls)
	}
}

func TestMissingFolderStopsUpload(t *testing.T) {
	calls := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(404) }))
	defer server.Close()
	source := filepath.Join(t.TempDir(), "book.epub")
	if err := os.WriteFile(source, []byte("book"), 0600); err != nil {
		t.Fatal(err)
	}
	client := Client{Email: "test", Password: "fixture", HTTP: server.Client(), Base: server.URL + "/dav/"}
	if err := client.Upload(context.Background(), "/missing", source); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("unexpected upload, requests: %d", calls)
	}
}

func TestRejectsDotSegments(t *testing.T) {
	for _, folder := range []string{"../other", "/books/../other", "books\\other"} {
		if _, err := remoteURL(endpoint, folder, "book.epub"); err == nil {
			t.Errorf("accepted %q", folder)
		}
	}
}
