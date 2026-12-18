package zlib

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// IReaderConfig points at an iReader (掌阅) e-reader exposing its WiFi Import
// web server on the local network.
type IReaderConfig struct {
	IP string `json:"ip"`
}

const ireaderPort = 10123

// ireaderUploadTimeout covers slow Wi-Fi transfers of large books.
const ireaderUploadTimeout = 5 * time.Minute

// IReaderDevice describes an iReader device found on the network.
type IReaderDevice struct {
	IP    string
	Model string
}

func ireaderBaseURL(ip string) string {
	return fmt.Sprintf("http://%s:%d", ip, ireaderPort)
}

var ireaderHTTPClient = &http.Client{Timeout: 10 * time.Second}

// IReaderPing reports whether baseURL serves the device's WiFi Import page.
// The page is the only fingerprint iReader devices expose on port 10123.
func IReaderPing(baseURL string) bool {
	resp, err := ireaderHTTPClient.Get(baseURL + "/")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if err != nil {
		return false
	}
	return strings.Contains(string(body), "<title>WiFi")
}

// IReaderScan probes the local network for devices serving iReader's WiFi
// Import page on port 10123.
func IReaderScan() ([]IReaderDevice, error) {
	open := scanLANPort(ireaderPort)

	devices := make([]IReaderDevice, 0, len(open))
	for _, ip := range open {
		if !IReaderPing(ireaderBaseURL(ip)) {
			continue
		}
		devices = append(devices, IReaderDevice{IP: ip, Model: "iReader Device"})
	}
	return devices, nil
}

// newIReaderUploadRequest builds the multipart upload request the device's
// web page sends: Filename and Upload as plain fields plus a Filedata part,
// with the whole body declared as application/octet-stream (no boundary).
func newIReaderUploadRequest(uploadURL, filePath string) (*http.Request, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	name := filepath.Base(filePath)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("Filename", name); err != nil {
		return nil, err
	}
	part, err := writer.CreateFormFile("Filedata", name)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, err
	}
	if err := writer.WriteField("Upload", "Submit Query"); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, uploadURL, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	return req, nil
}

type ireaderUploadResponse struct {
	Code    *int   `json:"code"`
	Message string `json:"message"`
}

// SendToIReader uploads filePath to the device in cfg via its WiFi Import
// web server and returns the file name reported as delivered.
func SendToIReader(filePath string, cfg IReaderConfig) (string, error) {
	return ireaderUpload(ireaderBaseURL(cfg.IP), filePath)
}

func ireaderUpload(baseURL, filePath string) (string, error) {
	base := strings.TrimRight(baseURL, "/")
	endpoints := []string{base + "/test.php?action=addBook", base + "/?action=addBook"}
	client := &http.Client{Timeout: ireaderUploadTimeout}

	var lastStatus int
	var lastBody []byte
	for i, endpoint := range endpoints {
		req, err := newIReaderUploadRequest(endpoint, filePath)
		if err != nil {
			return "", err
		}
		resp, err := client.Do(req)
		if err != nil {
			return "", fmt.Errorf("cannot reach iReader at %s: %w", strings.TrimPrefix(base, "http://"), err)
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if readErr != nil {
			return "", readErr
		}
		lastStatus, lastBody = resp.StatusCode, data
		if i == 0 && (resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed) {
			// Older firmware serves the handler at the root instead of /test.php.
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("iReader upload failed (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(data)))
		}
		var parsed ireaderUploadResponse
		_ = json.Unmarshal(data, &parsed)
		if parsed.Code != nil && *parsed.Code != 0 {
			return "", fmt.Errorf("iReader upload failed: %s", strings.TrimSpace(string(data)))
		}
		return filepath.Base(filePath), nil
	}
	return "", fmt.Errorf("iReader upload failed (HTTP %d): %s", lastStatus, strings.TrimSpace(string(lastBody)))
}
