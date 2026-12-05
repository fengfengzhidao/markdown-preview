//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func startMenuShortcutPath() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "Microsoft", "Windows", "Start Menu", "Programs", "墨页.lnk"), nil
}

func (s *AppService) hasStartMenuShortcut() bool {
	path, err := startMenuShortcutPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

func (s *AppService) createStartMenuShortcut() error {
	shortcut, err := startMenuShortcutPath()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	quote := func(value string) string { return "'" + strings.ReplaceAll(value, "'", "''") + "'" }
	script := fmt.Sprintf(
		"$ws = New-Object -ComObject WScript.Shell; $l = $ws.CreateShortcut(%s); $l.TargetPath = %s; $l.WorkingDirectory = %s; $l.IconLocation = %s; $l.Description = '墨页 - 本地 Markdown 阅读器'; $l.Save()",
		quote(shortcut), quote(exe), quote(filepath.Dir(exe)), quote(exe+",0"),
	)
	output, err := exec.Command("powershell", "-NoProfile", "-Command", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("创建快捷方式失败：%s", strings.TrimSpace(string(output)))
	}
	return nil
}

func (s *AppService) removeStartMenuShortcut() error {
	path, err := startMenuShortcutPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}