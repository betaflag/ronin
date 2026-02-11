package agent

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func LoadOrCreateID() string {
	// Store ID alongside config so it's the same in interactive and service mode
	dir := filepath.Dir(ConfigPath())
	path := filepath.Join(dir, "agent-id")

	data, err := os.ReadFile(path)
	if err == nil {
		id := strings.TrimSpace(string(data))
		if id != "" {
			return id
		}
	}

	id := generateID()
	_ = os.MkdirAll(dir, 0755)
	_ = os.WriteFile(path, []byte(id), 0600)
	return id
}

func generateID() string {
	hostname, _ := os.Hostname()
	b := make([]byte, 2)
	rand.Read(b)
	return fmt.Sprintf("%s-%04x", hostname, b)
}
