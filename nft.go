package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const (
	nftFamily  = "inet"
	nftTable   = "sniproxy"
)

func nftTableExists() bool {
	return exec.Command("nft", "list", "table", nftFamily, nftTable).Run() == nil
}

func applyNftables(xrayPort int) error {
	var script string
	if nftTableExists() {
		script += fmt.Sprintf("delete table %s %s\n", nftFamily, nftTable)
	}
	script += fmt.Sprintf(`
table %s %s {
    chain prerouting {
        type nat hook prerouting priority dstnat; policy accept;
        tcp dport 443 redirect to :%d
    }
    chain input {
        type filter hook input priority filter - 5; policy accept;
        tcp dport %d accept
    }
}
`, nftFamily, nftTable, xrayPort, xrayPort)
	return runNft(script)
}

func clearNftables() {
	if nftTableExists() {
		exec.Command("nft", "delete", "table", nftFamily, nftTable).Run() //nolint:errcheck
	}
}

func runNft(script string) error {
	tmp, err := os.CreateTemp("", "nft-*.nft")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(script); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()
	out, err := exec.Command("nft", "-f", tmp.Name()).CombinedOutput()
	if err != nil {
		return fmt.Errorf("nft: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
