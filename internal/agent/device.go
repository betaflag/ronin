package agent

import (
	"fmt"
	"runtime"

	"github.com/shirou/gopsutil/v3/host"
)

type hardwareInfo struct {
	ModelID      string
	ModelName    string
	Manufacturer string
	SerialNumber string
}

type DeviceInfo struct {
	OSVersion    string
	PlatformName string
	ModelID      string
	ModelName    string
	Manufacturer string
	SerialNumber string
}

func CollectDeviceInfo() DeviceInfo {
	info := DeviceInfo{}

	if hi, err := host.Info(); err == nil {
		info.OSVersion = hi.PlatformVersion

		switch runtime.GOOS {
		case "darwin":
			info.PlatformName = fmt.Sprintf("macOS %s", hi.PlatformVersion)
		default:
			if hi.Platform != "" {
				info.PlatformName = hi.Platform
				if hi.PlatformVersion != "" {
					info.PlatformName += " " + hi.PlatformVersion
				}
			}
		}
	}

	hw := collectHardwareInfo()
	info.ModelID = hw.ModelID
	info.ModelName = hw.ModelName
	info.Manufacturer = hw.Manufacturer
	info.SerialNumber = hw.SerialNumber

	return info
}
