package zlib

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// scanLANPort returns IPs on likely local prefixes that accept a TCP
// connection on port. It prefers the local subnet and falls back to common
// home-router defaults.
func scanLANPort(port int) []string {
	var ips []string
	for _, prefix := range lanNetworkPrefixes() {
		for i := 1; i <= 254; i++ {
			ips = append(ips, fmt.Sprintf("%s.%d", prefix, i))
			if len(ips) >= 762 {
				break
			}
		}
		if len(ips) >= 762 {
			break
		}
	}

	probeTimeout := 800 * time.Millisecond
	var mu sync.Mutex
	var open []string
	var wg sync.WaitGroup
	sem := make(chan struct{}, 128)
	for _, ip := range ips {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", ip, port), probeTimeout)
			if err != nil {
				return
			}
			conn.Close()
			mu.Lock()
			open = append(open, ip)
			mu.Unlock()
		}(ip)
	}
	wg.Wait()
	return open
}

// lanNetworkPrefixes returns the local /24 first, then common defaults.
func lanNetworkPrefixes() []string {
	var prefixes []string
	if conn, err := net.DialTimeout("udp", "8.8.8.8:80", 500*time.Millisecond); err == nil {
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
			parts := strings.Split(addr.IP.String(), ".")
			if len(parts) == 4 {
				prefixes = append(prefixes, strings.Join(parts[:3], "."))
			}
		}
		conn.Close()
	}
	for _, prefix := range []string{
		"192.168.0", "192.168.1", "192.168.2", "192.168.3",
		"192.168.31", "192.168.50", "192.168.88",
		"10.0.0", "10.0.1", "172.16.0", "172.16.1",
	} {
		found := false
		for _, p := range prefixes {
			if p == prefix {
				found = true
				break
			}
		}
		if !found {
			prefixes = append(prefixes, prefix)
		}
	}
	return prefixes
}
