package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/signal"
	"syscall"
	"time"
)

func logJSON(level, msg string, data map[string]interface{}) {
	entry := map[string]interface{}{
		"ts":    time.Now().UTC().Format(time.RFC3339),
		"level": level,
		"msg":   msg,
	}
	if data != nil {
		entry["data"] = data
	}
	b, _ := json.Marshal(entry)
	fmt.Println(string(b))
}

func main() {
	logJSON("info", "sniproxy-nft starting", nil)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	var lastPort int

	doSync := func() {
		port, err := getXrayPort()
		if err != nil {
			logJSON("error", "get xray port failed", map[string]interface{}{"error": err.Error()})
			return
		}
		if port == lastPort {
			return
		}
		if err := applyNftables(port); err != nil {
			logJSON("error", "nftables failed", map[string]interface{}{"error": err.Error()})
			return
		}
		lastPort = port
		logJSON("info", "nftables applied", map[string]interface{}{
			"redirect": fmt.Sprintf("443 → %d", port),
		})
	}

	doSync()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			clearNftables()
			return
		case <-ticker.C:
			doSync()
		}
	}
}
