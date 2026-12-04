package main

import (
	"path/filepath"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		first, second string
		want          int
	}{
		{"1.0.1", "1.0.0", 1},
		{"1.1.0", "1.0.9", 1},
		{"2.0.0", "1.9.9", 1},
		{"1.0.0", "1.0.0", 0},
		{"1.0.0", "1.0.1", -1},
		{"1.0", "1.0.0", 0},
	}
	for _, item := range cases {
		if got := compareVersions(item.first, item.second); got != item.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", item.first, item.second, got, item.want)
		}
	}
}

func TestSettingsProxyRoundtrip(t *testing.T) {
	directory := t.TempDir()
	store := &settingsStore{path: filepath.Join(directory, "settings.json")}
	if _, err := store.saveProxy(true, " http://127.0.0.1:7890 "); err != nil {
		t.Fatal(err)
	}
	if got := store.get(); !got.ProxyEnabled || got.ProxyAddress != "http://127.0.0.1:7890" {
		t.Fatalf("settings not stored: %+v", got)
	}
	reloaded := (&settingsStore{path: store.path}).get()
	if !reloaded.ProxyEnabled || reloaded.ProxyAddress != "http://127.0.0.1:7890" {
		t.Fatalf("settings not persisted: %+v", reloaded)
	}
}

func TestGithubClientProxySchemes(t *testing.T) {
	directory := t.TempDir()
	service := &AppService{settings: &settingsStore{path: filepath.Join(directory, "settings.json")}}
	for _, address := range []string{"http://127.0.0.1:7890", "socks5://127.0.0.1:7897"} {
		if _, err := service.settings.saveProxy(true, address); err != nil {
			t.Fatal(err)
		}
		if _, err := service.githubClient(0); err != nil {
			t.Fatalf("proxy %q rejected: %v", address, err)
		}
	}
	if _, err := service.settings.saveProxy(true, "ftp://127.0.0.1:21"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.githubClient(0); err == nil {
		t.Fatal("unsupported proxy scheme accepted")
	}
}