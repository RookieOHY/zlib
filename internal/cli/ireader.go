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

var ireaderCmd = &cobra.Command{
	Use:   "ireader",
	Short: "Send files to an iReader (掌阅) e-reader over the local network",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var ireaderFindCmd = &cobra.Command{
	Use:   "find",
	Short: "Find iReader devices on the local network",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		lipgloss.Fprintln(os.Stderr, "Scanning the local network for iReader devices...")
		devices, err := zlib.IReaderScan()
		if err != nil {
			return err
		}
		if len(devices) == 0 {
			lipgloss.Fprintln(os.Stdout, fmt.Sprintf("%s No iReader device found. Open %s on the device and keep it on the same Wi-Fi.", colorFaint(symbolInfo), colorCyan("WiFi Import")))
			return nil
		}
		for _, dev := range devices {
			lipgloss.Fprintf(os.Stdout, "%s %s (%s)\n", colorGreen(symbolSuccess), colorCyan(dev.IP), dev.Model)
		}
		lipgloss.Fprintf(os.Stdout, "%s Save one as default: zlib ireader config --ip <address>\n", colorFaint(symbolInfo))
		return nil
	},
}

var ireaderConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Set or show the default iReader device",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ip, _ := cmd.Flags().GetString("ip")
		if strings.TrimSpace(ip) != "" {
			cfg := zlib.IReaderConfig{IP: strings.TrimSpace(ip)}
			if err := config.SaveIReaderConfig(cfg); err != nil {
				return err
			}
			lipgloss.Fprintf(os.Stdout, "%s Default iReader device saved: %s\n", colorGreen(symbolSuccess), colorCyan(cfg.IP))
			return nil
		}
		cfg, err := config.LoadIReaderConfig()
		if err != nil {
			lipgloss.Fprintln(os.Stdout, fmt.Sprintf("%s No default iReader device yet; run: %s", colorFaint(symbolInfo), colorCyan("zlib ireader config --ip <address>")))
			return nil
		}
		lipgloss.Fprintf(os.Stdout, "Default iReader device: %s\n", colorCyan(cfg.IP))
		return nil
	},
}

var ireaderSendCmd = &cobra.Command{
	Use:   "send <file>",
	Short: "Send a local file to an iReader device",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("pass the file to send, e.g. zlib ireader send ./book.epub")
		}
		filePath, err := expandTilde(args[0])
		if err != nil {
			return err
		}
		if _, err := os.Stat(filePath); err != nil {
			return fmt.Errorf("file not found: %s", filePath)
		}
		cfg, err := resolveIReaderTarget(cmd)
		if err != nil {
			return err
		}
		lipgloss.Fprintf(os.Stderr, "Sending to iReader at %s...\n", cfg.IP)
		dest, err := zlib.SendToIReader(filePath, cfg)
		if err != nil {
			return err
		}
		lipgloss.Fprintf(os.Stdout, "%s Sent %s to iReader at %s (%s)\n", colorGreen(symbolSuccess), colorCyan(filePath), colorCyan(cfg.IP), dest)
		return nil
	},
}

// resolveIReaderTarget picks the device from --ip, the saved config, or a
// network scan; a single scan hit is remembered as the default.
func resolveIReaderTarget(cmd *cobra.Command) (zlib.IReaderConfig, error) {
	ip, _ := cmd.Flags().GetString("ip")
	if strings.TrimSpace(ip) != "" {
		return zlib.IReaderConfig{IP: strings.TrimSpace(ip)}, nil
	}
	cfg, err := config.LoadIReaderConfig()
	if err == nil && cfg.IP != "" {
		return cfg, nil
	} else if err != nil && !os.IsNotExist(err) {
		return zlib.IReaderConfig{}, err
	}

	lipgloss.Fprintln(os.Stderr, "No saved iReader device; scanning the local network...")
	devices, err := zlib.IReaderScan()
	if err != nil {
		return zlib.IReaderConfig{}, err
	}
	if len(devices) == 0 {
		return zlib.IReaderConfig{}, fmt.Errorf("no iReader device found; open %s on the device, then retry or set one with %s", colorCyan("WiFi Import"), colorCyan("zlib ireader config --ip <address>"))
	}
	if len(devices) > 1 {
		var lines []string
		for _, dev := range devices {
			lines = append(lines, fmt.Sprintf("  %s (%s)", dev.IP, dev.Model))
		}
		return zlib.IReaderConfig{}, fmt.Errorf("multiple iReader devices found:\n%s\npick one with --ip or %s", strings.Join(lines, "\n"), colorCyan("zlib ireader config --ip <address>"))
	}
	cfg = zlib.IReaderConfig{IP: devices[0].IP}
	_ = config.SaveIReaderConfig(cfg)
	lipgloss.Fprintf(os.Stderr, "%s Found %s (%s); saved as default\n", symbolInfo, colorCyan(cfg.IP), devices[0].Model)
	return cfg, nil
}

func init() {
	ireaderCmd.AddCommand(ireaderFindCmd, ireaderConfigCmd, ireaderSendCmd)
	ireaderSendCmd.Flags().String("ip", "", "iReader device IP (default: saved config or network scan)")
	ireaderConfigCmd.Flags().String("ip", "", "iReader device IP to save as default")
}
