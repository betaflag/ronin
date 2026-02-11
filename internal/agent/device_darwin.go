package agent

import (
	"fmt"
	"os/exec"
	"strings"
)

func collectHardwareInfo() hardwareInfo {
	info := hardwareInfo{Manufacturer: "Apple Inc."}

	out, err := exec.Command("system_profiler", "SPHardwareDataType").Output()
	if err != nil {
		return info
	}

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if k, v, ok := strings.Cut(line, ": "); ok {
			switch strings.TrimSpace(k) {
			case "Model Name":
				info.ModelName = v
			case "Model Identifier":
				info.ModelID = v
			case "Chip":
				if info.ModelName != "" {
					info.ModelName += " (" + v + ")"
				}
			case "Serial Number (system)":
				info.SerialNumber = v
			}
		}
	}

	return info
}

func collectLastLogin() string {
	out, err := exec.Command("last", "-1", "-t", "console").Output()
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
	out, err := exec.Command("ioreg", "-c", "IOHIDSystem", "-d", "4").Output()
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "HIDIdleTime") {
			// Line format: "HIDIdleTime" = 1234567890
			if _, v, ok := strings.Cut(line, "= "); ok {
				v = strings.TrimSpace(v)
				var ns int64
				fmt.Sscanf(v, "%d", &ns)
				return ns / 1_000_000_000
			}
		}
	}
	return 0
}
