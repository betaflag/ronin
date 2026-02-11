package agent

import (
	"fmt"
	"os/exec"
	"strings"
)

func collectHardwareInfo() hardwareInfo {
	info := hardwareInfo{}

	out, err := exec.Command("powershell", "-NoProfile", "-Command",
		"Get-CimInstance Win32_ComputerSystem | Select-Object -Property Manufacturer,Model | Format-List").Output()
	if err != nil {
		return info
	}

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if k, v, ok := strings.Cut(line, ":"); ok {
			switch strings.TrimSpace(k) {
			case "Manufacturer":
				info.Manufacturer = strings.TrimSpace(v)
			case "Model":
				model := strings.TrimSpace(v)
				info.ModelID = model
				info.ModelName = model
			}
		}
	}

	// Serial number from BIOS
	snOut, err := exec.Command("powershell", "-NoProfile", "-Command",
		"(Get-CimInstance Win32_BIOS).SerialNumber").Output()
	if err == nil {
		if sn := strings.TrimSpace(string(snOut)); sn != "" {
			info.SerialNumber = sn
		}
	}

	return info
}

func collectLastLogin() string {
	out, err := exec.Command("powershell", "-NoProfile", "-Command",
		"(Get-CimInstance Win32_ComputerSystem).UserName").Output()
	if err != nil {
		return ""
	}
	user := strings.TrimSpace(string(out))
	// Strip domain prefix (DOMAIN\user → user)
	if _, after, ok := strings.Cut(user, `\`); ok {
		return after
	}
	return user
}

func collectIdleSecs() int64 {
	out, err := exec.Command("powershell", "-NoProfile", "-Command", `
Add-Type @'
using System;
using System.Runtime.InteropServices;
public struct LASTINPUTINFO {
    public uint cbSize;
    public uint dwTime;
}
public class IdleCheck {
    [DllImport("user32.dll")]
    public static extern bool GetLastInputInfo(ref LASTINPUTINFO plii);
    public static uint GetIdleMs() {
        LASTINPUTINFO lii = new LASTINPUTINFO();
        lii.cbSize = (uint)Marshal.SizeOf(typeof(LASTINPUTINFO));
        GetLastInputInfo(ref lii);
        return (uint)Environment.TickCount - lii.dwTime;
    }
}
'@
[IdleCheck]::GetIdleMs()
`).Output()
	if err != nil {
		return 0
	}
	var ms int64
	fmt.Sscanf(strings.TrimSpace(string(out)), "%d", &ms)
	return ms / 1000
}
