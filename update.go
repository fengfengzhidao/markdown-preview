package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

// UpdateInfo describes the latest GitHub release relative to the running version.
type UpdateInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	Notes          string `json:"notes"`
	PublishedAt    string `json:"publishedAt"`
	AssetName      string `json:"assetName"`
	AssetURL       string `json:"assetURL"`
	AssetSize      int64  `json:"assetSize"`
}

func (s *AppService) GetSettings() Settings {
	return s.settings.get()
}

func (s *AppService) SaveProxySettings(enabled bool, address string) (Settings, error) {
	return s.settings.saveProxy(enabled, address)
}

// githubClient builds an HTTP client that routes through the configured proxy.
func (s *AppService) githubClient(timeout time.Duration) (*http.Client, error) {
	transport := &http.Transport{}
	settings := s.settings.get()
	if settings.ProxyEnabled && settings.ProxyAddress != "" {
		address, err := url.Parse(settings.ProxyAddress)
		if err != nil || address.Host == "" {
			return nil, fmt.Errorf("代理地址无效，请填写如 http://127.0.0.1:7890")
		}
		switch strings.ToLower(address.Scheme) {
		case "http", "https":
			transport.Proxy = http.ProxyURL(address)
		case "socks5", "socks5h":
			dialer, err := proxy.SOCKS5("tcp", address.Host, nil, proxy.Direct)
			if err != nil {
				return nil, fmt.Errorf("代理不可用，%w", err)
			}
			contextDialer, ok := dialer.(proxy.ContextDialer)
			if !ok {
				return nil, fmt.Errorf("代理不支持上下文拨号")
			}
			transport.DialContext = contextDialer.DialContext
		default:
			return nil, fmt.Errorf("不支持的代理协议 %q，仅支持 http/https/socks5", address.Scheme)
		}
	}
	return &http.Client{Transport: transport, Timeout: timeout}, nil
}

func platformAssetName() string {
	if runtime.GOOS == "windows" {
		return "MarkdownLite-windows-amd64.zip"
	}
	return "MarkdownLite-darwin-" + runtime.GOARCH + ".zip"
}

func compareVersions(first, second string) int {
	firstParts := strings.Split(first, ".")
	secondParts := strings.Split(second, ".")
	for index := 0; index < 3; index++ {
		var firstValue, secondValue int
		if index < len(firstParts) {
			firstValue, _ = strconv.Atoi(firstParts[index])
		}
		if index < len(secondParts) {
			secondValue, _ = strconv.Atoi(secondParts[index])
		}
		if firstValue != secondValue {
			if firstValue > secondValue {
				return 1
			}
			return -1
		}
	}
	return 0
}

func (s *AppService) CheckUpdate() (UpdateInfo, error) {
	client, err := s.githubClient(30 * time.Second)
	if err != nil {
		return UpdateInfo{}, err
	}
	request, err := http.NewRequest("GET", "https://api.github.com/repos/"+releaseRepository+"/releases/latest", nil)
	if err != nil {
		return UpdateInfo{}, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "Moye/"+appVersion)
	response, err := client.Do(request)
	if err != nil {
		return UpdateInfo{}, fmt.Errorf("无法连接 GitHub，%w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return UpdateInfo{}, fmt.Errorf("GitHub 上还没有可用的 Release")
	}
	if response.StatusCode != http.StatusOK {
		return UpdateInfo{}, fmt.Errorf("GitHub 返回状态 %d", response.StatusCode)
	}
	var release struct {
		TagName     string `json:"tag_name"`
		Body        string `json:"body"`
		PublishedAt string `json:"published_at"`
		Assets      []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
			Size               int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(response.Body).Decode(&release); err != nil {
		return UpdateInfo{}, fmt.Errorf("解析 Release 信息失败，%w", err)
	}
	info := UpdateInfo{
		CurrentVersion: appVersion,
		LatestVersion:  strings.TrimPrefix(release.TagName, "v"),
		Notes:          release.Body,
		PublishedAt:    release.PublishedAt,
	}
	info.HasUpdate = compareVersions(info.LatestVersion, appVersion) > 0
	wanted := platformAssetName()
	for _, asset := range release.Assets {
		if asset.Name == wanted {
			info.AssetName = asset.Name
			info.AssetURL = asset.BrowserDownloadURL
			info.AssetSize = asset.Size
			break
		}
	}
	return info, nil
}

func (s *AppService) TestGitHubConnection() (string, error) {
	client, err := s.githubClient(15 * time.Second)
	if err != nil {
		return "", err
	}
	start := time.Now()
	request, err := http.NewRequest("GET", "https://api.github.com/repos/"+releaseRepository, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", "Moye/"+appVersion)
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("连接失败，%w", err)
	}
	defer response.Body.Close()
	io.Copy(io.Discard, response.Body)
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub 返回状态 %d", response.StatusCode)
	}
	return fmt.Sprintf("连接成功，耗时 %d ms", time.Since(start).Milliseconds()), nil
}

// DownloadAndInstallUpdate fetches the platform package and schedules a restart
// that swaps in the new build. The RPC returns before the app closes so the UI
// can show a farewell notice.
func (s *AppService) DownloadAndInstallUpdate() error {
	info, err := s.CheckUpdate()
	if err != nil {
		return err
	}
	if !info.HasUpdate {
		return fmt.Errorf("当前已是最新版本")
	}
	if info.AssetURL == "" {
		return fmt.Errorf("该 Release 没有适用于当前平台的安装包")
	}
	client, err := s.githubClient(10 * time.Minute)
	if err != nil {
		return err
	}
	staging, err := os.MkdirTemp("", "moye-update-*")
	if err != nil {
		return err
	}
	if err := downloadFile(client, info.AssetURL, filepath.Join(staging, "update.zip")); err != nil {
		os.RemoveAll(staging)
		return err
	}
	if err := s.applyUpdate(staging); err != nil {
		os.RemoveAll(staging)
		return err
	}
	go func() {
		time.Sleep(time.Second)
		s.allowClose.Store(true)
		s.window.Close()
	}()
	return nil
}

func downloadFile(client *http.Client, address, target string) error {
	request, err := http.NewRequest("GET", address, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "Moye/"+appVersion)
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("下载失败，%w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("下载返回状态 %d", response.StatusCode)
	}
	file, err := os.Create(target)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := io.Copy(file, response.Body); err != nil {
		return fmt.Errorf("写入安装包失败，%w", err)
	}
	return file.Sync()
}

func extractZipFile(zipPath, name, target string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, file := range reader.File {
		if path.Base(file.Name) != name {
			continue
		}
		source, err := file.Open()
		if err != nil {
			return err
		}
		defer source.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
		if err != nil {
			return err
		}
		defer out.Close()
		if _, err := io.Copy(out, source); err != nil {
			return err
		}
		return out.Sync()
	}
	return fmt.Errorf("安装包中缺少 %s", name)
}

func unzipAll(zipPath, target string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer reader.Close()
	cleanTarget := filepath.Clean(target)
	for _, file := range reader.File {
		name := filepath.Clean(file.Name)
		if strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			continue
		}
		dest := filepath.Join(target, name)
		if dest != cleanTarget && !strings.HasPrefix(dest, cleanTarget+string(os.PathSeparator)) {
			continue
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(dest, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		if file.FileInfo().Mode()&os.ModeSymlink != 0 {
			source, err := file.Open()
			if err != nil {
				return err
			}
			link, err := io.ReadAll(source)
			source.Close()
			if err != nil {
				return err
			}
			if err := os.Symlink(string(link), dest); err != nil {
				return err
			}
			continue
		}
		source, err := file.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, file.Mode())
		if err != nil {
			source.Close()
			return err
		}
		_, err = io.Copy(out, source)
		source.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}