package client

import (
	"fmt"
	"os"
	"sic/common/payload"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/host"
)

func GetStats() {
	brief := payload.State {}

	hostname, err := os.Hostname()
	if err == nil {
		brief.Hostname = hostname
	}

	CpuStat, err := cpu.Counts(true)
	if err == nil {
		brief.CPUTotal = CpuStat
	}

	load, err := load.Avg()
	if err == nil {
		brief.CPUPercent = load.Load5 / float64(brief.CPUTotal)
	}

	vm, err := mem.VirtualMemory()
	if err == nil {
		brief.MemoryTotal = vm.Total
		brief.MemoryPercent = vm.UsedPercent / 100
	}

	disk, err := disk.Usage("/")
	if err == nil {
		brief.DiskTotal = disk.Total
		brief.DiskUsed = disk.Used
	}

	kernel_version, err := host.KernelVersion()
	if err == nil {
		brief.KernelVersion = kernel_version
	}

	kernel_arch, err := host.KernelArch()
	if err == nil {
		brief.KernelArch = kernel_arch
	}

	platform, famile, version, err := host.PlatformInformation()
	if err == nil {
		brief.Platform = platform
		brief.PFamily = famile
		brief.PVersion = version
	}

	fmt.Println(brief)
}