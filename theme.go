package main

import "github.com/wailsapp/wails/v3/pkg/application"

// SetDarkMode switches the window background and the native chrome theme.
// It is defined cross-platform so generated bindings expose it on every OS.
func (s *AppService) SetDarkMode(enabled bool) {
	background := application.NewRGB(255, 255, 255)
	if enabled {
		background = application.NewRGB(24, 25, 28)
	}
	s.window.SetBackgroundColour(background)
	s.applyWindowTheme(enabled)
}