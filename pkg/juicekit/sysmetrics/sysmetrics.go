package sysmetrics

import (
	"net"
	"runtime"
	"time"
)

// DiskInfo summarizes free and total space on a volume/path.
type DiskInfo struct {
	Path    string
	TotalGB float64
	FreeGB  float64
	UsedPct float64
}

// NetIface summarizes one active network interface.
type NetIface struct {
	Name  string
	Addrs []string
	Up    bool
}

// Snapshot holds instant native system metrics (zero PowerShell spawn overhead).
type Snapshot struct {
	OS          string
	Arch        string
	CPUs        int
	Uptime      time.Duration
	MemTotalGB  float64
	MemUsedGB   float64
	MemUsedPct  float64
	Disks       []DiskInfo
	Interfaces  []NetIface
	CollectedAt time.Time
}

// Collect gathers a fast (<5ms) native snapshot.
func Collect() Snapshot {
	snap := Snapshot{
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		CPUs:        runtime.NumCPU(),
		CollectedAt: time.Now(),
	}
	collectPlatform(&snap)

	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if (iface.Flags&net.FlagLoopback) != 0 || (iface.Flags&net.FlagUp) == 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil || len(addrs) == 0 {
				continue
			}
			ni := NetIface{Name: iface.Name, Up: true}
			for _, a := range addrs {
				ni.Addrs = append(ni.Addrs, a.String())
			}
			snap.Interfaces = append(snap.Interfaces, ni)
		}
	}
	return snap
}
