package client

import (
	"os"
	"sic/common/payload"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/host"
)

func GetStats() (payload.State) {
	Brief := payload.State {}

	hostname, err := os.Hostname()
	if err == nil {
		Brief.Hostname = hostname
	}

	CpuStat, err := cpu.Counts(true)
	if err == nil {
		Brief.CPUTotal = CpuStat
	}

	load, err := load.Avg()
	if err == nil {
		Brief.CPUPercent = load.Load5 / float64(Brief.CPUTotal)
	}

	vm, err := mem.VirtualMemory()
	if err == nil {
		Brief.MemoryTotal = vm.Total
		Brief.MemoryPercent = vm.UsedPercent / 100
	}

	disk, err := disk.Usage("/")
	if err == nil {
		Brief.DiskTotal = disk.Total
		Brief.DiskUsed = disk.Used
	}

	kernel_version, err := host.KernelVersion()
	if err == nil {
		Brief.KernelVersion = kernel_version
	}

	kernel_arch, err := host.KernelArch()
	if err == nil {
		Brief.KernelArch = kernel_arch
	}

	platform, famile, version, err := host.PlatformInformation()
	if err == nil {
		Brief.Platform = platform
		Brief.PFamily = famile
		Brief.PVersion = version
	}

	return Brief
}