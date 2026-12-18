package zlib

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// HanwangConfig points at a Hanwang (汉王) e-reader exposing its WiFi Transfer
// web server on the local network.
type HanwangConfig struct {
	IP string `json:"ip"`
}

const hanwangPort = 9310

// hanwangUploadTimeout covers slow Wi-Fi transfers of large books.
const hanwangUploadTimeout = 5 * time.Minute

// HanwangDevice describes a Hanwang device found on the network.
type HanwangDevice struct {
	IP    string
	Model string
}

func hanwangBaseURL(ip string) string {
	return fmt.Sprintf("http://%s:%d", ip, hanwangPort)
}

var hanwangHTTPClient = &http.Client{Timeout: 10 * time.Second}

// HanwangPing reports whether baseURL answers with a web page, which is how
// the device's WiFi Transfer server announces itself.
func HanwangPing(baseURL string) bool {
	resp, err := hanwangHTTPClient.Get(baseURL + "/")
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
	lower := strings.ToLower(string(body))
	return strings.Contains(lower, "<html") || strings.Contains(lower, "<!doctype") || strings.Contains(lower, "<title")
}

// HanwangScan probes the local network for devices serving Hanwang's WiFi
// Transfer page on port 9310.
func HanwangScan() ([]HanwangDevice, error) {
	open := scanLANPort(hanwangPort)

	devices := make([]HanwangDevice, 0, len(open))
	for _, ip := range open {
		if !HanwangPing(hanwangBaseURL(ip)) {
			continue
		}
		devices = append(devices, HanwangDevice{IP: ip, Model: "Hanwang Device"})
	}
	return devices, nil
}

// newHanwangUploadRequest builds the multipart upload request Hanwang's WiFi
// Transfer page sends to /files: a newfile part with the document and a
// fileName field carrying the URL-encoded name.
func newHanwangUploadRequest(uploadURL, filePath string) (*http.Request, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	name := filepath.Base(filePath)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("newfile", name)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, err
	}
	// Match the device page's quote(fileName) call: spaces become %20 rather
	// than the + that QueryEscape emits for form encoding.
	encodedName := strings.ReplaceAll(url.QueryEscape(name), "+", "%20")
	if err := writer.WriteField("fileName", encodedName); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, uploadURL, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req, nil
}

// SendToHanwang uploads filePath to the device in cfg via its WiFi Transfer
// web server and returns the delivered file name.
func SendToHanwang(filePath string, cfg HanwangConfig) (string, error) {
	return hanwangUpload(hanwangBaseURL(cfg.IP), filePath)
}

func hanwangUpload(baseURL, filePath string) (string, error) {
	base := strings.TrimRight(baseURL, "/")
	req, err := newHanwangUploadRequest(base+"/files", filePath)
	if err != nil {
		return "", err
	}

	client := &http.Client{Timeout: hanwangUploadTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("cannot reach Hanwang at %s: %w", strings.TrimPrefix(base, "http://"), err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("Hanwang upload failed (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return filepath.Base(filePath), nil
}
