//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// applyUpdate unpacks the new .app bundle and launches a detached script that
// waits for this process to exit, merges the new bundle over the current one,
// moves the staging directory to the Trash and relaunches the app.
func (s *AppService) applyUpdate(staging string) error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return err
	}
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(exePath)))
	extracted := filepath.Join(staging, "extracted")
	if err := unzipAll(filepath.Join(staging, "update.zip"), extracted); err != nil {
		return err
	}
	newApp := filepath.Join(extracted, "MarkdownLite.app")
	if info, err := os.Stat(newApp); err != nil || !info.IsDir() {
		return fmt.Errorf("安装包中缺少 MarkdownLite.app")
	}
	script := filepath.Join(staging, "update.sh")
	content := fmt.Sprintf("#!/bin/bash\nwhile kill -0 %d 2>/dev/null; do sleep 1; done\nditto \"%s\" \"%s\"\nmv -f \"%s\" \"$HOME/.Trash/moye-update-%d\" 2>/dev/null\nopen \"%s\"\n", os.Getpid(), newApp, bundle, staging, time.Now().Unix(), bundle)
	if err := os.WriteFile(script, []byte(content), 0700); err != nil {
		return err
	}
	cmd := exec.Command("/bin/bash", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法启动更新程序，%w", err)
	}
	return nil
}