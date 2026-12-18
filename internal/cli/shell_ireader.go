package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
)

// openIReader handles /ireader, /ireader send [file] and /ireader config in the shell.
func (m *shellModel) openIReader(arg string) tea.Cmd {
	if arg == "config" {
		cfg, err := config.LoadIReaderConfig()
		if err != nil && !os.IsNotExist(err) {
			m.setError(err.Error())
			return nil
		}
		form := newInlineForm("iReader settings", "Save", []formField{
			{label: "Device IP", value: cfg.IP, hint: "shown by WiFi Import on the device, e.g. 192.168.1.30"},
		})
		form.validate = func(fields []formField) error {
			_, err := shellIReaderConfig(fields)
			return err
		}
		return m.open("ireader-config", form)
	}
	if path, ok := strings.CutPrefix(arg, "send "); ok {
		path = strings.TrimSpace(path)
		if strings.HasPrefix(path, "\"") {
			if !strings.HasSuffix(path, "\"") || len(path) < 2 {
				m.setError("Close the quoted file path")
				return nil
			}
			path = path[1 : len(path)-1]
		}
		if path == "" {
			m.setError("Use /ireader send <file>")
			return nil
		}
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			m.setError("File not found: " + path)
			return nil
		}
		m.ireaderPath = path
		return m.open("ireader-confirm", shellConfirm{title: "Send to iReader?", detail: filepath.Base(path), action: "Send"})
	}
	if arg != "" && arg != "send" {
		m.setError("Use /ireader send <file> or /ireader config")
		return nil
	}
	dir := filePickerStartDir()
	return m.open("ireader-file", newIReaderFileModel(dir))
}

func shellIReaderConfig(fields []formField) (zlib.IReaderConfig, error) {
	ip := strings.TrimSpace(fields[0].value)
	if ip == "" {
		return zlib.IReaderConfig{}, fmt.Errorf("device IP is required; WiFi Import shows it on the device")
	}
	return zlib.IReaderConfig{IP: ip}, nil
}

func (m *shellModel) saveIReader(fields []formField) tea.Cmd {
	cfg, err := shellIReaderConfig(fields)
	if err == nil {
		err = config.SaveIReaderConfig(cfg)
	}
	if err != nil {
		if form, ok := m.page.(inlineForm); ok {
			form.accepted = false
			form.message = "Could not save iReader settings: " + err.Error()
			m.page = form
		}
		return nil
	}
	m.openInfo("iReader settings saved", "Device\n"+bookCell(cfg.IP))
	return nil
}

func (m *shellModel) sendIReader(path string) tea.Cmd {
	cfg, err := config.LoadIReaderConfig()
	if err != nil || cfg.IP == "" {
		if m.deliveryReturn != nil {
			return m.returnToDownloadCompletion(noticeInfo, "Set up iReader with /ireader config")
		}
		m.openInfo("iReader setup required", "Save your device IP with /ireader config\n(The IP is shown by WiFi Import on the device.)")
		return nil
	}
	return m.open("ireader-send", newIReaderSendModel(path, cfg))
}

// — ireader send model (spinner during WiFi Import upload) —

type ireaderSendModel struct {
	width, height int
	filePath      string
	cfg           zlib.IReaderConfig
	spinner       spinner.Model
	err           error
	done          bool
}

type ireaderSendDoneMsg struct {
	dest string
}

func newIReaderSendModel(filePath string, cfg zlib.IReaderConfig) ireaderSendModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(currentTheme.Accent)
	return ireaderSendModel{filePath: filePath, cfg: cfg, spinner: s}
}

func (m ireaderSendModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.sendCmd())
}

func (m ireaderSendModel) sendCmd() tea.Cmd {
	return func() tea.Msg {
		dest, err := zlib.SendToIReader(m.filePath, m.cfg)
		if err != nil {
			return errMsg{err}
		}
		return ireaderSendDoneMsg{dest: dest}
	}
}

func (m ireaderSendModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case errMsg:
		m.err = msg.err
		return m, tea.Quit
	case ireaderSendDoneMsg:
		m.done = true
		return m, tea.Quit
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.err = fmt.Errorf("stopped waiting; the upload may still complete")
			return m, tea.Quit
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m ireaderSendModel) View() tea.View {
	return screenView(m.width, m.height, "Send to iReader", bookCell(m.filePath), fmt.Sprintf("  %s Uploading to %s...\n", m.spinner.View(), m.cfg.IP), "", uiKey("ctrl+c", "stop waiting"))
}
