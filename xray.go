package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const configPathPrefix = "/internal/get-config?token="

func parseConfigURL(configURL string) (sockPart, token string, err error) {
	s := strings.TrimPrefix(configURL, "http+unix://")
	idx := strings.Index(s, configPathPrefix)
	if idx < 0 {
		return "", "", fmt.Errorf("unexpected config URL: %s", configURL)
	}
	sockPart = strings.TrimSuffix(s[:idx], ":")
	token = s[idx+len(configPathPrefix):]
	if sockPart == "" || token == "" {
		return "", "", fmt.Errorf("unexpected config URL: %s", configURL)
	}
	return sockPart, token, nil
}

// getXrayPort finds the rw-core process in /proc, reads its unix socket
// config URL, queries the socket, and returns the active vless port.
func getXrayPort() (int, error) {
	entries, err := filepath.Glob("/proc/*/cmdline")
	if err != nil {
		return 0, err
	}
	for _, path := range entries {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if !bytes.Contains(data, []byte("rw-core")) {
			continue
		}
		args := bytes.Split(data, []byte{0})
		for i, arg := range args {
			if string(arg) == "-config" && i+1 < len(args) {
				pid := strings.Split(path, "/")[2]
				return fetchXrayPort(pid, string(args[i+1]))
			}
		}
	}
	return 0, fmt.Errorf("rw-core process not found in /proc")
}

// fetchXrayPort connects to the xray unix socket and returns the port of the first vless inbound.
func fetchXrayPort(pid, configURL string) (int, error) {
	sockPart, token, err := parseConfigURL(configURL)
	if err != nil {
		return 0, err
	}
	httpPath := configPathPrefix + token

	var sockDial string
	switch {
	case strings.HasPrefix(sockPart, "@"):
		// Linux abstract unix socket (remnawave node v2.8+)
		sockDial = sockPart
	case strings.HasPrefix(sockPart, "/"):
		sockDial = "/proc/" + pid + "/root" + sockPart
	default:
		return 0, fmt.Errorf("unexpected config URL: %s", configURL)
	}

	client := &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", sockDial)
			},
		},
	}

	resp, err := client.Get("http://x" + httpPath)
	if err != nil {
		return 0, fmt.Errorf("socket request: %w", err)
	}
	defer resp.Body.Close()

	var cfg struct {
		Inbounds []struct {
			Protocol string `json:"protocol"`
			Port     int    `json:"port"`
		} `json:"inbounds"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		return 0, fmt.Errorf("parse xray config: %w", err)
	}

	for _, ib := range cfg.Inbounds {
		if ib.Protocol == "vless" {
			return ib.Port, nil
		}
	}
	return 0, fmt.Errorf("no vless inbound in xray config")
}
