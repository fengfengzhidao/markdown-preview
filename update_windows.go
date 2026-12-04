//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// applyUpdate extracts the new executable beside the running one and launches a
// detached batch script that waits for this process to exit, swaps the binary
// and relaunches it.
func (s *AppService) applyUpdate(staging string) error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return err
	}
	newExe := filepath.Join(filepath.Dir(exePath), "MarkdownLite.exe.new")
	if err := extractZipFile(filepath.Join(staging, "update.zip"), "MarkdownLite.exe", newExe); err != nil {
		return err
	}
	pid := os.Getpid()
	script := filepath.Join(staging, "update.bat")
	content := fmt.Sprintf("@echo off\r\n:wait\r\ntasklist /FI \"PID eq %d\" 2>nul | find \"%d\" >nul\r\nif not errorlevel 1 (timeout /t 1 /nobreak >nul & goto wait)\r\nmove /Y \"%s\" \"%s\" >nul\r\nstart \"\" \"%s\"\r\n", pid, pid, newExe, exePath, exePath)
	if err := os.WriteFile(script, []byte(content), 0600); err != nil {
		return err
	}
	cmd := exec.Command("cmd", "/C", "start", "", "/MIN", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008 | 0x00000200}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法启动更新程序，%w", err)
	}
	return nil
}