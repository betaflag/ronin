package agent

import (
	"net"
	"os"
	"runtime"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"

	"github.com/betaflag/ronin/internal/protocol"
)

func CollectSysInfo(device DeviceInfo) protocol.HeartbeatPayload {
	hostname, _ := os.Hostname()

	cpuPct := 0.0
	if pcts, err := cpu.Percent(0, false); err == nil && len(pcts) > 0 {
		cpuPct = pcts[0]
	}

	memPct := 0.0
	if vm, err := mem.VirtualMemory(); err == nil {
		memPct = vm.UsedPercent
	}

	diskPct := 0.0
	root := "/"
	if runtime.GOOS == "windows" {
		root = "C:\\"
	}
	if du, err := disk.Usage(root); err == nil {
		diskPct = du.UsedPercent
	}

	var uptimeSecs int64
	if uptime, err := host.Uptime(); err == nil {
		uptimeSecs = int64(uptime)
	}

	ip := localIP()

	return protocol.HeartbeatPayload{
		Hostname:     hostname,
		OS:           runtime.GOOS,
		Arch:         runtime.GOARCH,
		IP:           ip,
		OSVersion:    device.OSVersion,
		PlatformName: device.PlatformName,
		ModelID:      device.ModelID,
		ModelName:    device.ModelName,
		Manufacturer: device.Manufacturer,
		SerialNumber: device.SerialNumber,
		CPUPct:       cpuPct,
		MemPct:       memPct,
		DiskPct:      diskPct,
		UptimeSecs:   uptimeSecs,
		LastLogin:    collectLastLogin(),
		IdleSecs:     collectIdleSecs(),
	}
}

func localIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() && ipNet.IP.To4() != nil {
			return ipNet.IP.String()
		}
	}
	return ""
}
