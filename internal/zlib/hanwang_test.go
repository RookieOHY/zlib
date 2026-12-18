package zlib

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHanwangPingDetectsTransferPage(t *testing.T) {
	device := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "<!DOCTYPE html><html><title>WiFi Transfer</title></html>")
	}))
	defer device.Close()
	if !HanwangPing(device.URL) {
		t.Fatal("WiFi Transfer page was not recognized")
	}

	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"ok":true}`)
	}))
	defer other.Close()
	if HanwangPing(other.URL) {
		t.Fatal("non-HTML response was treated as a Hanwang device")
	}
}

func TestSendToHanwangUploadsNewfileAndEncodedName(t *testing.T) {
	path := filepath.Join(t.TempDir(), "汉 王.epub")
	content := []byte("hanwang-book-bytes")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}

	var gotPath string
	var gotFileName, gotEncodedName string
	var gotFile []byte
	var parseErr error
	device := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			parseErr = err
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		gotEncodedName = r.FormValue("fileName")
		file, header, err := r.FormFile("newfile")
		if err != nil {
			http.Error(w, "missing newfile", http.StatusBadRequest)
			return
		}
		defer file.Close()
		gotFileName = header.Filename
		gotFile, _ = io.ReadAll(file)
		w.WriteHeader(http.StatusOK)
	}))
	defer device.Close()

	req, err := newHanwangUploadRequest(device.URL+"/files", path)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	if parseErr != nil {
		t.Fatalf("parse form: %v", parseErr)
	}
	if resp.StatusCode != http.StatusOK || gotPath != "/files" {
		t.Fatalf("upload hit %s with HTTP %d", gotPath, resp.StatusCode)
	}
	if gotEncodedName != "%E6%B1%89%20%E7%8E%8B.epub" {
		t.Fatalf("fileName = %q, want URL-encoded name with %%20 spaces", gotEncodedName)
	}
	if gotFileName != "汉 王.epub" || !bytes.Equal(gotFile, content) {
		t.Fatalf("uploaded file = %q (%q), want book content", gotFileName, gotFile)
	}

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no space left", http.StatusInternalServerError)
	}))
	defer failing.Close()
	if _, err := hanwangUpload(failing.URL, path); err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("error = %v, want HTTP 500 failure", err)
	}
}
