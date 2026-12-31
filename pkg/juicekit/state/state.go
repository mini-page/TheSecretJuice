package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
)

// Config persists TheSecretJuice enable/disable toggles, preferences, and external plugins.
type Config struct {
	Version         string            `json:"version"`
	Theme           string            `json:"theme"`
	Enabled         map[string]bool   `json:"enabled"`
	ExternalPlugins []string          `json:"external_plugins,omitempty"`
	InstalledBins   map[string]string `json:"installed_bins,omitempty"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

func defaultConfig() *Config {
	return &Config{
		Version:       "4.0.0",
		Theme:         "juice",
		Enabled:       map[string]bool{},
		InstalledBins: map[string]string{},
		UpdatedAt:     time.Now(),
	}
}

// Path returns ~/.juice/state.json.
func Path() string {
	return filepath.Join(manifest.ResolveDataDir(), "state.json")
}

// Load reads state.json, returning defaults if absent.
func Load() (*Config, error) {
	p := Path()
	raw, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultConfig(), nil
		}
		return defaultConfig(), err
	}
	cfg := defaultConfig()
	if err := json.Unmarshal(raw, cfg); err != nil {
		return defaultConfig(), err
	}
	if cfg.Enabled == nil {
		cfg.Enabled = map[string]bool{}
	}
	if cfg.InstalledBins == nil {
		cfg.InstalledBins = map[string]string{}
	}
	if cfg.Theme == "" {
		cfg.Theme = "juice"
	}
	return cfg, nil
}

// Save writes state.json atomically.
func (c *Config) Save() error {
	c.UpdatedAt = time.Now()
	p := Path()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// IsEnabled checks whether a module is toggled ON, falling back to its manifest default.
func (c *Config) IsEnabled(m manifest.ModuleManifest) bool {
	if c == nil || c.Enabled == nil {
		return m.DefaultEnabled
	}
	if v, ok := c.Enabled[strings.ToLower(m.Name)]; ok {
		return v
	}
	return m.DefaultEnabled
}

// SetEnabled toggles a module ON or OFF.
func (c *Config) SetEnabled(name string, on bool) {
	if c.Enabled == nil {
		c.Enabled = map[string]bool{}
	}
	c.Enabled[strings.ToLower(strings.TrimSpace(name))] = on
}

// RegisterBin records a deployed binary path for a module.
func (c *Config) RegisterBin(name, binPath string) {
	if c.InstalledBins == nil {
		c.InstalledBins = map[string]string{}
	}
	c.InstalledBins[strings.ToLower(strings.TrimSpace(name))] = binPath
}

// UnregisterBin removes a deployed binary record.
func (c *Config) UnregisterBin(name string) {
	delete(c.InstalledBins, strings.ToLower(strings.TrimSpace(name)))
}

// AddExternalPlugin tracks an external plugin directory.
func (c *Config) AddExternalPlugin(dir string) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	for _, existing := range c.ExternalPlugins {
		if strings.EqualFold(existing, abs) {
			return
		}
	}
	c.ExternalPlugins = append(c.ExternalPlugins, abs)
}

// RemoveExternalPlugin stops tracking an external plugin directory.
func (c *Config) RemoveExternalPlugin(nameOrDir string) {
	target := strings.ToLower(strings.TrimSpace(nameOrDir))
	kept := c.ExternalPlugins[:0]
	for _, p := range c.ExternalPlugins {
		if strings.EqualFold(p, target) || strings.EqualFold(filepath.Base(p), target) {
			continue
		}
		kept = append(kept, p)
	}
	c.ExternalPlugins = kept
}
