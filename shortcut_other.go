//go:build !windows

package main

import "fmt"

func (s *AppService) hasStartMenuShortcut() bool { return false }

func (s *AppService) createStartMenuShortcut() error {
	return fmt.Errorf("开始菜单快捷方式仅支持 Windows")
}

func (s *AppService) removeStartMenuShortcut() error { return nil }