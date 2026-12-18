package cli

import (
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
	"github.com/spf13/cobra"
)

var hanwangCmd = &cobra.Command{
	Use:   "hanwang",
	Short: "Send files to a Hanwang (汉王) e-reader over the local network",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var hanwangFindCmd = &cobra.Command{
	Use:   "find",
	Short: "Find Hanwang devices on the local network",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		lipgloss.Fprintln(os.Stderr, "Scanning the local network for Hanwang devices...")
		devices, err := zlib.HanwangScan()
		if err != nil {
			return err
		}
		if len(devices) == 0 {
			lipgloss.Fprintln(os.Stdout, fmt.Sprintf("%s No Hanwang device found. Open %s on the device and keep it on the same Wi-Fi.", colorFaint(symbolInfo), colorCyan("WiFi Transfer")))
			return nil
		}
		for _, dev := range devices {
			lipgloss.Fprintf(os.Stdout, "%s %s (%s)\n", colorGreen(symbolSuccess), colorCyan(dev.IP), dev.Model)
		}
		lipgloss.Fprintf(os.Stdout, "%s Save one as default: zlib hanwang config --ip <address>\n", colorFaint(symbolInfo))
		return nil
	},
}

var hanwangConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Set or show the default Hanwang device",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ip, _ := cmd.Flags().GetString("ip")
		if strings.TrimSpace(ip) != "" {
			cfg := zlib.HanwangConfig{IP: strings.TrimSpace(ip)}
			if err := config.SaveHanwangConfig(cfg); err != nil {
				return err
			}
			lipgloss.Fprintf(os.Stdout, "%s Default Hanwang device saved: %s\n", colorGreen(symbolSuccess), colorCyan(cfg.IP))
			return nil
		}
		cfg, err := config.LoadHanwangConfig()
		if err != nil {
			lipgloss.Fprintln(os.Stdout, fmt.Sprintf("%s No default Hanwang device yet; run: %s", colorFaint(symbolInfo), colorCyan("zlib hanwang config --ip <address>")))
			return nil
		}
		lipgloss.Fprintf(os.Stdout, "Default Hanwang device: %s\n", colorCyan(cfg.IP))
		return nil
	},
}

var hanwangSendCmd = &cobra.Command{
	Use:   "send <file>",
	Short: "Send a local file to a Hanwang device",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("pass the file to send, e.g. zlib hanwang send ./book.epub")
		}
		filePath, err := expandTilde(args[0])
		if err != nil {
			return err
		}
		if _, err := os.Stat(filePath); err != nil {
			return fmt.Errorf("file not found: %s", filePath)
		}
		cfg, err := resolveHanwangTarget(cmd)
		if err != nil {
			return err
		}
		lipgloss.Fprintf(os.Stderr, "Sending to Hanwang at %s...\n", cfg.IP)
		dest, err := zlib.SendToHanwang(filePath, cfg)
		if err != nil {
			return err
		}
		lipgloss.Fprintf(os.Stdout, "%s Sent %s to Hanwang at %s (%s)\n", colorGreen(symbolSuccess), colorCyan(filePath), colorCyan(cfg.IP), dest)
		return nil
	},
}

// resolveHanwangTarget picks the device from --ip, the saved config, or a
// network scan; a single scan hit is remembered as the default.
func resolveHanwangTarget(cmd *cobra.Command) (zlib.HanwangConfig, error) {
	ip, _ := cmd.Flags().GetString("ip")
	if strings.TrimSpace(ip) != "" {
		return zlib.HanwangConfig{IP: strings.TrimSpace(ip)}, nil
	}
	cfg, err := config.LoadHanwangConfig()
	if err == nil && cfg.IP != "" {
		return cfg, nil
	} else if err != nil && !os.IsNotExist(err) {
		return zlib.HanwangConfig{}, err
	}

	lipgloss.Fprintln(os.Stderr, "No saved Hanwang device; scanning the local network...")
	devices, err := zlib.HanwangScan()
	if err != nil {
		return zlib.HanwangConfig{}, err
	}
	if len(devices) == 0 {
		return zlib.HanwangConfig{}, fmt.Errorf("no Hanwang device found; open %s on the device, then retry or set one with %s", colorCyan("WiFi Transfer"), colorCyan("zlib hanwang config --ip <address>"))
	}
	if len(devices) > 1 {
		var lines []string
		for _, dev := range devices {
			lines = append(lines, fmt.Sprintf("  %s (%s)", dev.IP, dev.Model))
		}
		return zlib.HanwangConfig{}, fmt.Errorf("multiple Hanwang devices found:\n%s\npick one with --ip or %s", strings.Join(lines, "\n"), colorCyan("zlib hanwang config --ip <address>"))
	}
	cfg = zlib.HanwangConfig{IP: devices[0].IP}
	_ = config.SaveHanwangConfig(cfg)
	lipgloss.Fprintf(os.Stderr, "%s Found %s (%s); saved as default\n", symbolInfo, colorCyan(cfg.IP), devices[0].Model)
	return cfg, nil
}

func init() {
	hanwangCmd.AddCommand(hanwangFindCmd, hanwangConfigCmd, hanwangSendCmd)
	hanwangSendCmd.Flags().String("ip", "", "Hanwang device IP (default: saved config or network scan)")
	hanwangConfigCmd.Flags().String("ip", "", "Hanwang device IP to save as default")
}
