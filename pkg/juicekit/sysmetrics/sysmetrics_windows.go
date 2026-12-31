//go:build windows

package sysmetrics

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetDiskFreeSpaceExW  = kernel32.NewProc("GetDiskFreeSpaceExW")
	procGetTickCount64       = kernel32.NewProc("GetTickCount64")
)

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

func collectPlatform(snap *Snapshot) {
	// Uptime
	r1, _, _ := procGetTickCount64.Call()
	snap.Uptime = time.Duration(r1) * time.Millisecond

	// RAM
	var ms memoryStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	ok, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms)))
	if ok != 0 && ms.TotalPhys > 0 {
		const gb = 1024 * 1024 * 1024
		snap.MemTotalGB = float64(ms.TotalPhys) / gb
		snap.MemUsedGB = float64(ms.TotalPhys-ms.AvailPhys) / gb
		snap.MemUsedPct = float64(ms.MemoryLoad)
	}

	// Disk C:\ (and D:\ if present)
	for _, root := range []string{`C:\`, `D:\`, `E:\`} {
		p, err := syscall.UTF16PtrFromString(root)
		if err != nil {
			continue
		}
		var freeAvail, totalBytes, totalFree uint64
		ret, _, _ := procGetDiskFreeSpaceExW.Call(
			uintptr(unsafe.Pointer(p)),
			uintptr(unsafe.Pointer(&freeAvail)),
			uintptr(unsafe.Pointer(&totalBytes)),
			uintptr(unsafe.Pointer(&totalFree)),
		)
		if ret != 0 && totalBytes > 0 {
			const gb = 1024 * 1024 * 1024
			usedPct := (float64(totalBytes-totalFree) / float64(totalBytes)) * 100
			snap.Disks = append(snap.Disks, DiskInfo{
				Path:    root,
				TotalGB: float64(totalBytes) / gb,
				FreeGB:  float64(totalFree) / gb,
				UsedPct: usedPct,
			})
		}
	}
}
