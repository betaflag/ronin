package agent

import (
	"os/exec"
	"strconv"
	"strings"
)

func checkFirewall() bool {
	out, err := exec.Command("netsh", "advfirewall", "show", "allprofiles", "state").Output()
	if err != nil {
		return false
	}
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		if strings.Contains(line, "State") && strings.Contains(line, "OFF") {
			return false
		}
	}
	return true
}

func checkDiskEncryption() bool {
	out, err := exec.Command("manage-bde", "-status", "C:").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "Protection On")
}

func checkPendingUpdates() (int, error) {
	out, err := exec.Command("powershell", "-NoProfile", "-Command",
		`(New-Object -ComObject Microsoft.Update.Session).CreateUpdateSearcher().Search("IsInstalled=0").Updates.Count`).Output()
	if err != nil {
		return -1, err
	}
	count, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return -1, err
	}
	return count, nil
}
