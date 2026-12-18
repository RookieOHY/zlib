package cli

import (
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/config"
	zlib "github.com/heartleo/zlib/internal/zlib"
)

func TestShellHanwangCommandListed(t *testing.T) {
	found := false
	for _, c := range shellCommands {
		if c.name == "hanwang" {
			found = true
		}
	}
	if !found {
		t.Fatal("/hanwang missing from the command list")
	}
}

func TestShellHanwangConfigFormRequiresIP(t *testing.T) {
	isolateConfigHome(t)
	m := newShellModel()
	m.dispatch("/hanwang config")
	form, ok := m.page.(inlineForm)
	if !ok || m.kind != "hanwang-config" {
		t.Fatalf("kind = %q, want the Hanwang settings form", m.kind)
	}
	if err := form.validate(form.fields); err == nil || !strings.Contains(err.Error(), "IP") {
		t.Fatalf("empty device IP accepted: %v", err)
	}
}

func TestShellHanwangConfigRoundTrip(t *testing.T) {
	isolateConfigHome(t)
	cfg, err := shellHanwangConfig([]formField{{value: " 192.168.1.40 "}})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IP != "192.168.1.40" {
		t.Fatalf("cfg = %+v, want trimmed IP", cfg)
	}
	if err := config.SaveHanwangConfig(cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.LoadHanwangConfig()
	if err != nil {
		t.Fatal(err)
	}
	if loaded != cfg {
		t.Fatalf("loaded = %+v, want %+v", loaded, cfg)
	}
}

func TestShellHanwangSendRequiresSetup(t *testing.T) {
	isolateConfigHome(t)
	m := newShellModel()
	path := writeTempFile(t, "book.epub")
	m.sendHanwang(path)
	if m.infoTitle != "Hanwang setup required" {
		t.Fatalf("infoTitle = %q, want the setup notice", m.infoTitle)
	}
}

func TestShellHanwangSendOpensUploadPage(t *testing.T) {
	isolateConfigHome(t)
	if err := config.SaveHanwangConfig(zlib.HanwangConfig{IP: "192.168.1.40"}); err != nil {
		t.Fatal(err)
	}
	m := newShellModel()
	path := writeTempFile(t, "book.epub")
	m.sendHanwang(path)
	if m.kind != "hanwang-send" {
		t.Fatalf("kind = %q, want the Hanwang upload page", m.kind)
	}
	if _, ok := m.page.(hanwangSendModel); !ok {
		t.Fatal("hanwang-send page is not a hanwangSendModel")
	}
}

func TestShellHanwangSendFileConfirmFlow(t *testing.T) {
	isolateConfigHome(t)
	if err := config.SaveHanwangConfig(zlib.HanwangConfig{IP: "192.168.1.40"}); err != nil {
		t.Fatal(err)
	}
	m := newShellModel()
	path := writeTempFile(t, "book.epub")
	m.dispatch("/hanwang send " + path)
	if m.kind != "hanwang-confirm" {
		t.Fatalf("kind = %q, want the Hanwang confirm page", m.kind)
	}
}
