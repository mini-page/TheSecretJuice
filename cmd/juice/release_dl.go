package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
)

const releaseBaseURL = "https://github.com/mini-page/TheSecretJuice/releases/latest/download/"

// downloadReleaseBinary fetches a standalone binary directly from GitHub Releases
// and verifies SHA-256 against checksums.txt when juice.exe is used standalone with no repo cloned.
func downloadReleaseBinary(m manifest.ModuleManifest, deployDir string) (string, time.Duration, error) {
	t0 := time.Now()
	if err := os.MkdirAll(deployDir, 0o755); err != nil {
		return "", 0, err
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	asset := fmt.Sprintf("%s-%s-%s%s", m.Binary, runtime.GOOS, runtime.GOARCH, ext)
	client := &http.Client{Timeout: 60 * time.Second}

	// Fetch checksums.txt (best-effort; verify if present).
	expectedHash := ""
	if cResp, err := client.Get(releaseBaseURL + "checksums.txt"); err == nil {
		raw, _ := io.ReadAll(io.LimitReader(cResp.Body, 256*1024))
		_ = cResp.Body.Close()
		if cResp.StatusCode == http.StatusOK {
			text := strings.TrimPrefix(string(raw), "\xef\xbb\xbf")
			for _, line := range strings.Split(text, "\n") {
				fields := strings.Fields(line)
				if len(fields) == 2 && fields[1] == asset {
					expectedHash = strings.ToLower(fields[0])
					break
				}
			}
		}
	}

	resp, err := client.Get(releaseBaseURL + asset)
	if err != nil {
		return "", time.Since(t0), fmt.Errorf("download %s failed: %w", asset, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", time.Since(t0), fmt.Errorf("release asset %s returned HTTP %d", asset, resp.StatusCode)
	}

	outPath := filepath.Join(deployDir, m.BinaryFileName())
	tmp := outPath + ".download"
	f, err := os.Create(tmp)
	if err != nil {
		return "", time.Since(t0), err
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, h), resp.Body); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return "", time.Since(t0), err
	}
	_ = f.Close()

	gotHash := hex.EncodeToString(h.Sum(nil))
	if expectedHash != "" && gotHash != expectedHash {
		_ = os.Remove(tmp)
		return "", time.Since(t0), fmt.Errorf("SHA-256 mismatch for %s (expected %s, got %s)", asset, expectedHash, gotHash)
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(tmp, 0o755)
	}
	if err := os.Rename(tmp, outPath); err != nil {
		return "", time.Since(t0), err
	}
	return outPath, time.Since(t0), nil
}
