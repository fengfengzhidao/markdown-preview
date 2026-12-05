//go:build !windows

package main

// applyWindowTheme is a no-op on non-Windows platforms; the native title bar
// follows the system appearance there.
func (s *AppService) applyWindowTheme(enabled bool) {}