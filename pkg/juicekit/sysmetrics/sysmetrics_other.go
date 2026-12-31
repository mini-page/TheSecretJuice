//go:build !windows

package sysmetrics

func collectPlatform(snap *Snapshot) {
	// Non-Windows fallback leaves platform-specific memory/disk fields zeroed cleanly.
}
