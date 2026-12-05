package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Settings holds user preferences persisted across launches.
type Settings struct {
	ProxyEnabled bool   `json:"proxyEnabled"`
	ProxyAddress string `json:"proxyAddress"`
	// ShortcutOptOut records that the user removed the Start Menu shortcut and
	// does not want it recreated on launch.
	ShortcutOptOut bool `json:"shortcutOptOut,omitempty"`
}

type settingsStore struct {
	mu     sync.Mutex
	path   string
	loaded bool
	state  Settings
}

func (s *settingsStore) loadLocked() error {
	if s.loaded {
		return nil
	}
	if s.path == "" {
		folder, err := os.UserConfigDir()
		if err != nil {
			return fmt.Errorf("无法获取设置保存目录，%w", err)
		}
		s.path = filepath.Join(folder, "Moye", "settings.json")
	}
	data, err := os.ReadFile(s.path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("无法读取设置，%w", err)
	}
	state := Settings{}
	if err == nil {
		if err := json.Unmarshal(data, &state); err != nil {
			return fmt.Errorf("设置格式无效，%w", err)
		}
	}
	state.ProxyAddress = strings.TrimSpace(state.ProxyAddress)
	s.state = state
	s.loaded = true
	return nil
}

func (s *settingsStore) get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return Settings{}
	}
	return s.state
}

func (s *settingsStore) saveProxy(enabled bool, address string) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return Settings{}, err
	}
	next := s.state
	next.ProxyEnabled = enabled
	next.ProxyAddress = strings.TrimSpace(address)
	return s.saveLocked(next)
}

func (s *settingsStore) setShortcutOptOut(optOut bool) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return Settings{}, err
	}
	next := s.state
	next.ShortcutOptOut = optOut
	return s.saveLocked(next)
}

func (s *settingsStore) saveLocked(next Settings) (Settings, error) {
	if next == s.state {
		return s.state, nil
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return Settings{}, err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return Settings{}, fmt.Errorf("无法创建设置目录，%w", err)
	}
	if err := writeAtomic(s.path, data, 0600); err != nil {
		return Settings{}, fmt.Errorf("设置保存失败，%w", err)
	}
	s.state = next
	return s.state, nil
}