// Package config loads, normalizes and persists the DisplayHub configuration.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

const (
	AppName = "DisplayHub"

	DefaultHotkey = "Ctrl+Alt+M"
	DefaultListen = "0.0.0.0:17890"
	DefaultMacCmd = "m1ddc display 1 set input {value}"

	configDirName  = "displayhub"
	configFileName = "config.json"
)

// Config is the on-disk JSON document. Missing fields fall back to Default().
type Config struct {
	Version      int    `json:"version,omitempty"`
	Name         string `json:"name,omitempty"`
	SelfInput    string `json:"self_input,omitempty"`  // hex VCP 0x60 value of this machine, e.g. "0x11"
	OtherInput   string `json:"other_input,omitempty"` // VCP 0x60 value of the other machine
	Hotkey       string `json:"hotkey,omitempty"`      // e.g. "Ctrl+Alt+M", "Ctrl+Shift+F9", "Cmd+Alt+M"
	Listen       string `json:"listen,omitempty"`      // HTTP listen address for local API + peer endpoint
	PeerHost     string `json:"peer_host,omitempty"`   // host/IP of the other machine; empty disables peer fallback
	PeerPort     int    `json:"peer_port,omitempty"`   // 0 => port taken from Listen
	Token        string `json:"token,omitempty"`       // optional shared secret, sent as X-Token header
	Autostart    bool   `json:"autostart"`
	MonitorIndex int    `json:"monitor_index,omitempty"` // which physical monitor to drive, 0-based
	MacDDCCmd    string `json:"mac_ddc_cmd,omitempty"`   // macOS only: shell template, {value} replaced by decimal value
}

// Default returns the platform-appropriate defaults.
func Default() Config {
	c := Config{
		Version:    1,
		Name:       "windows",
		SelfInput:  "0x11",
		OtherInput: "0x0f",
		Hotkey:     DefaultHotkey,
		Listen:     DefaultListen,
		MacDDCCmd:  DefaultMacCmd,
	}
	if runtime.GOOS == "darwin" {
		c.Name = "mac"
		c.SelfInput = "0x0F"
		c.OtherInput = "0x11"
	}
	return c
}

// ParseInput parses a hex (0x..) or decimal value into a VCP 0x60 value.
func ParseInput(s string) (uint16, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("empty input value")
	}
	v, err := strconv.ParseUint(s, 0, 16)
	if err != nil {
		return 0, fmt.Errorf("invalid input value %q: %w", s, err)
	}
	return uint16(v), nil
}

// FormatInput renders a VCP 0x60 value the canonical way ("0x11").
func FormatInput(v uint16) string {
	return fmt.Sprintf("0x%02x", v)
}

// Dir returns the per-user config directory, creating it if needed.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, configDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// Store is a thread-safe holder of the configuration, backed by a JSON file.
type Store struct {
	mu   sync.RWMutex
	path string
	cfg  Config
}

// Load reads the config file, creating it with defaults when absent.
func Load() (*Store, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, configFileName)
	s := &Store{path: path}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		s.cfg = Default()
		if err := s.saveLocked(); err != nil {
			return nil, err
		}
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	cfg, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	s.cfg = cfg
	return s, nil
}

func parse(data []byte) (Config, error) {
	cfg := Default()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	normalize(&cfg)
	return cfg, nil
}

func normalize(c *Config) {
	def := Default()
	if c.Version == 0 {
		c.Version = def.Version
	}
	if strings.TrimSpace(c.Name) == "" {
		c.Name = def.Name
	}
	if strings.TrimSpace(c.Hotkey) == "" {
		c.Hotkey = DefaultHotkey
	}
	if strings.TrimSpace(c.Listen) == "" {
		c.Listen = DefaultListen
	}
	if strings.TrimSpace(c.MacDDCCmd) == "" {
		c.MacDDCCmd = DefaultMacCmd
	}
	if strings.TrimSpace(c.SelfInput) == "" {
		c.SelfInput = def.SelfInput
	} else if v, err := ParseInput(c.SelfInput); err == nil {
		c.SelfInput = FormatInput(v)
	}
	if strings.TrimSpace(c.OtherInput) == "" {
		c.OtherInput = def.OtherInput
	}
	if c.MonitorIndex < 0 {
		c.MonitorIndex = 0
	}
}

// Path returns the config file path.
func (s *Store) Path() string { return s.path }

// Get returns a copy of the current config.
func (s *Store) Get() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

// Update mutates the config under lock, normalizes and persists it.
func (s *Store) Update(fn func(*Config)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.cfg
	fn(&next)
	normalize(&next)
	s.cfg = next
	return s.saveLocked()
}

// Reload re-reads the file from disk.
func (s *Store) Reload() (Config, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return s.Get(), err
	}
	cfg, err := parse(data)
	if err != nil {
		return s.Get(), err
	}
	s.mu.Lock()
	s.cfg = cfg
	s.mu.Unlock()
	return cfg, nil
}

func (s *Store) saveLocked() error {
	b, err := json.MarshalIndent(s.cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(s.path, b, 0o644)
}
