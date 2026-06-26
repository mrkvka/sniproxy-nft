package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const nftTable = "inet sniproxy"

func applyNftables(xrayPort int) error {
	script := fmt.Sprintf(`
delete table %s
table %s {
    chain prerouting {
        type nat hook prerouting priority dstnat; policy accept;
        tcp dport 443 redirect to :%d
    }
}
`, nftTable, nftTable, xrayPort)
	return runNft(script)
}

func clearNftables() {
	exec.Command("nft", "delete", "table", nftTable).Run() //nolint:errcheck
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
