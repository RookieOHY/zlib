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

// openHanwang handles /hanwang, /hanwang send [file] and /hanwang config in the shell.
func (m *shellModel) openHanwang(arg string) tea.Cmd {
	if arg == "config" {
		cfg, err := config.LoadHanwangConfig()
		if err != nil && !os.IsNotExist(err) {
			m.setError(err.Error())
			return nil
		}
		form := newInlineForm("Hanwang settings", "Save", []formField{
			{label: "Device IP", value: cfg.IP, hint: "shown by WiFi Transfer on the device, e.g. 192.168.1.40"},
		})
		form.validate = func(fields []formField) error {
			_, err := shellHanwangConfig(fields)
			return err
		}
		return m.open("hanwang-config", form)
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
			m.setError("Use /hanwang send <file>")
			return nil
		}
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			m.setError("File not found: " + path)
			return nil
		}
		m.hanwangPath = path
		return m.open("hanwang-confirm", shellConfirm{title: "Send to Hanwang?", detail: filepath.Base(path), action: "Send"})
	}
	if arg != "" && arg != "send" {
		m.setError("Use /hanwang send <file> or /hanwang config")
		return nil
	}
	dir := filePickerStartDir()
	return m.open("hanwang-file", newHanwangFileModel(dir))
}

func shellHanwangConfig(fields []formField) (zlib.HanwangConfig, error) {
	ip := strings.TrimSpace(fields[0].value)
	if ip == "" {
		return zlib.HanwangConfig{}, fmt.Errorf("device IP is required; WiFi Transfer shows it on the device")
	}
	return zlib.HanwangConfig{IP: ip}, nil
}

func (m *shellModel) saveHanwang(fields []formField) tea.Cmd {
	cfg, err := shellHanwangConfig(fields)
	if err == nil {
		err = config.SaveHanwangConfig(cfg)
	}
	if err != nil {
		if form, ok := m.page.(inlineForm); ok {
			form.accepted = false
			form.message = "Could not save Hanwang settings: " + err.Error()
			m.page = form
		}
		return nil
	}
	m.openInfo("Hanwang settings saved", "Device\n"+bookCell(cfg.IP))
	return nil
}

func (m *shellModel) sendHanwang(path string) tea.Cmd {
	cfg, err := config.LoadHanwangConfig()
	if err != nil || cfg.IP == "" {
		if m.deliveryReturn != nil {
			return m.returnToDownloadCompletion(noticeInfo, "Set up Hanwang with /hanwang config")
		}
		m.openInfo("Hanwang setup required", "Save your device IP with /hanwang config\n(The IP is shown by WiFi Transfer on the device.)")
		return nil
	}
	return m.open("hanwang-send", newHanwangSendModel(path, cfg))
}

// — hanwang send model (spinner during WiFi Transfer upload) —

type hanwangSendModel struct {
	width, height int
	filePath      string
	cfg           zlib.HanwangConfig
	spinner       spinner.Model
	err           error
	done          bool
}

type hanwangSendDoneMsg struct {
	dest string
}

func newHanwangSendModel(filePath string, cfg zlib.HanwangConfig) hanwangSendModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(currentTheme.Accent)
	return hanwangSendModel{filePath: filePath, cfg: cfg, spinner: s}
}

func (m hanwangSendModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.sendCmd())
}

func (m hanwangSendModel) sendCmd() tea.Cmd {
	return func() tea.Msg {
		dest, err := zlib.SendToHanwang(m.filePath, m.cfg)
		if err != nil {
			return errMsg{err}
		}
		return hanwangSendDoneMsg{dest: dest}
	}
}

func (m hanwangSendModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case errMsg:
		m.err = msg.err
		return m, tea.Quit
	case hanwangSendDoneMsg:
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

func (m hanwangSendModel) View() tea.View {
	return screenView(m.width, m.height, "Send to Hanwang", bookCell(m.filePath), fmt.Sprintf("  %s Uploading to %s...\n", m.spinner.View(), m.cfg.IP), "", uiKey("ctrl+c", "stop waiting"))
}
