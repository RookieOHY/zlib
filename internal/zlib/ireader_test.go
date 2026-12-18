package zlib

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIReaderPingDetectsWiFiImportPage(t *testing.T) {
	device := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "<html><head><title>WiFi Import</title></head></html>")
	}))
	defer device.Close()
	if !IReaderPing(device.URL) {
		t.Fatal("WiFi Import page was not recognized")
	}

	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "<html><head><title>Router</title></head></html>")
	}))
	defer other.Close()
	if IReaderPing(other.URL) {
		t.Fatal("unrelated page was treated as an iReader")
	}
}

func TestSendToIReaderUploadsMultipart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "书 名.epub")
	content := []byte("ireader-book-bytes")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}

	var gotPath, gotQuery, gotContentType string
	var gotFields map[string]string
	var gotFileName string
	var gotFile []byte
	device := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery, gotContentType = r.URL.Path, r.URL.RawQuery, r.Header.Get("Content-Type")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		// The device page declares no boundary in Content-Type, so find it in
		// the first line of the multipart body the way the device does.
		firstLine, _, _ := bytes.Cut(body, []byte("\r\n"))
		boundary := strings.TrimPrefix(string(firstLine), "--")
		reader := multipart.NewReader(bytes.NewReader(body), boundary)
		gotFields = map[string]string{}
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Errorf("read part: %v", err)
				return
			}
			data, _ := io.ReadAll(part)
			if part.FormName() == "Filedata" {
				gotFileName = part.FileName()
				gotFile = data
			} else {
				gotFields[part.FormName()] = string(data)
			}
		}
		io.WriteString(w, `{"code":0}`)
	}))
	defer device.Close()

	// Route the helper at the test server; the production base URL is fixed.
	uploadURL := device.URL + "/test.php?action=addBook"
	req, err := newIReaderUploadRequest(uploadURL, path)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	if gotPath != "/test.php" || gotQuery != "action=addBook" {
		t.Fatalf("upload hit %s?%s, want /test.php?action=addBook", gotPath, gotQuery)
	}
	if gotContentType != "application/octet-stream" {
		t.Fatalf("Content-Type = %q, want boundary-less application/octet-stream", gotContentType)
	}
	if gotFields["Filename"] != "书 名.epub" || gotFields["Upload"] != "Submit Query" {
		t.Fatalf("fields = %v", gotFields)
	}
	if gotFileName != "书 名.epub" || !bytes.Equal(gotFile, content) {
		t.Fatalf("uploaded file = %q (%q), want book content", gotFileName, gotFile)
	}
}

func TestSendToIReaderFallsBackToRootAndRejectsErrorCode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "book.epub")
	if err := os.WriteFile(path, []byte("book"), 0o600); err != nil {
		t.Fatal(err)
	}

	var hits []string
	device := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits = append(hits, r.URL.Path)
		if r.URL.Path == "/test.php" {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, `{"code":0}`)
	}))
	defer device.Close()
	if _, err := ireaderUpload(device.URL, path); err != nil {
		t.Fatalf("fallback upload failed: %v", err)
	}
	if len(hits) != 2 || hits[0] != "/test.php" || hits[1] != "/" {
		t.Fatalf("paths = %v, want /test.php then /", hits)
	}

	rejecting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"code":1,"message":"disk full"}`)
	}))
	defer rejecting.Close()
	if _, err := ireaderUpload(rejecting.URL, path); err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("error = %v, want the device's rejection message", err)
	}
}
