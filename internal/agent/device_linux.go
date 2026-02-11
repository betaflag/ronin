package agent

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func collectHardwareInfo() hardwareInfo {
	info := hardwareInfo{}

	if data, err := os.ReadFile("/sys/class/dmi/id/product_name"); err == nil {
		name := strings.TrimSpace(string(data))
		info.ModelID = name
		info.ModelName = name
	}

	if data, err := os.ReadFile("/sys/class/dmi/id/sys_vendor"); err == nil {
		info.Manufacturer = strings.TrimSpace(string(data))
	}

	if data, err := os.ReadFile("/sys/class/dmi/id/product_serial"); err == nil {
		info.SerialNumber = strings.TrimSpace(string(data))
	}

	return info
}

func collectLastLogin() string {
	out, err := exec.Command("last", "-1", "-w").Output()
	if err != nil {
		return ""
	}
	line := strings.SplitN(string(out), "\n", 2)[0]
	fields := strings.Fields(line)
	if len(fields) > 0 && fields[0] != "wtmp" && fields[0] != "" {
		return fields[0]
	}
	return ""
}

func collectIdleSecs() int64 {
	out, err := exec.Command("xprintidle").Output()
	if err != nil {
		return 0
	}
	var ms int64
	if _, err := fmt.Sscanf(strings.TrimSpace(string(out)), "%d", &ms); err == nil {
		return ms / 1000
	}
	return 0
}
