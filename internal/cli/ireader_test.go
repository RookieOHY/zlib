package cli

import (
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/config"
	zlib "github.com/heartleo/zlib/internal/zlib"
)

func TestShellIReaderCommandListed(t *testing.T) {
	found := false
	for _, c := range shellCommands {
		if c.name == "ireader" {
			found = true
		}
	}
	if !found {
		t.Fatal("/ireader missing from the command list")
	}
}

func TestShellIReaderConfigFormRequiresIP(t *testing.T) {
	isolateConfigHome(t)
	m := newShellModel()
	m.dispatch("/ireader config")
	form, ok := m.page.(inlineForm)
	if !ok || m.kind != "ireader-config" {
		t.Fatalf("kind = %q, want the iReader settings form", m.kind)
	}
	if err := form.validate(form.fields); err == nil || !strings.Contains(err.Error(), "IP") {
		t.Fatalf("empty device IP accepted: %v", err)
	}
}

func TestShellIReaderConfigRoundTrip(t *testing.T) {
	isolateConfigHome(t)
	cfg, err := shellIReaderConfig([]formField{{value: " 192.168.1.30 "}})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IP != "192.168.1.30" {
		t.Fatalf("cfg = %+v, want trimmed IP", cfg)
	}
	if err := config.SaveIReaderConfig(cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.LoadIReaderConfig()
	if err != nil {
		t.Fatal(err)
	}
	if loaded != cfg {
		t.Fatalf("loaded = %+v, want %+v", loaded, cfg)
	}
}

func TestShellIReaderSendRequiresSetup(t *testing.T) {
	isolateConfigHome(t)
	m := newShellModel()
	path := writeTempFile(t, "book.epub")
	m.sendIReader(path)
	if m.infoTitle != "iReader setup required" {
		t.Fatalf("infoTitle = %q, want the setup notice", m.infoTitle)
	}
}

func TestShellIReaderSendOpensUploadPage(t *testing.T) {
	isolateConfigHome(t)
	if err := config.SaveIReaderConfig(zlib.IReaderConfig{IP: "192.168.1.30"}); err != nil {
		t.Fatal(err)
	}
	m := newShellModel()
	path := writeTempFile(t, "book.epub")
	m.sendIReader(path)
	if m.kind != "ireader-send" {
		t.Fatalf("kind = %q, want the iReader upload page", m.kind)
	}
	if _, ok := m.page.(ireaderSendModel); !ok {
		t.Fatal("ireader-send page is not an ireaderSendModel")
	}
}

func TestShellIReaderSendFileConfirmFlow(t *testing.T) {
	isolateConfigHome(t)
	if err := config.SaveIReaderConfig(zlib.IReaderConfig{IP: "192.168.1.30"}); err != nil {
		t.Fatal(err)
	}
	m := newShellModel()
	path := writeTempFile(t, "book.epub")
	m.dispatch("/ireader send " + path)
	if m.kind != "ireader-confirm" {
		t.Fatalf("kind = %q, want the iReader confirm page", m.kind)
	}
}
