package agent

import (
	"os/exec"
	"strings"
)

func checkFirewall() bool {
	out, err := exec.Command("defaults", "read", "/Library/Preferences/com.apple.alf", "globalstate").Output()
	if err != nil {
		return false
	}
	val := strings.TrimSpace(string(out))
	return val != "0"
}

func checkDiskEncryption() bool {
	out, err := exec.Command("fdesetup", "status").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "FileVault is On")
}

func checkPendingUpdates() (int, error) {
	out, err := exec.Command("softwareupdate", "-l").Output()
	if err != nil {
		return -1, err
	}
	count := 0
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "* Label:") {
			count++
		}
	}
	return count, nil
}
