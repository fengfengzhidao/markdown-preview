//go:build windows

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

func (s *AppService) applyWindowTheme(enabled bool) {
	titleColour := uint32(0x00fbfcfc)
	textColour := uint32(0x006e776a)
	borderColour := uint32(0x00e8eae8)
	if enabled {
		titleColour = 0x0024211f
		textColour = 0x00aea7a2
		borderColour = 0x00312d2b
	}
	application.InvokeSync(func() {
		hwnd := uintptr(s.window.NativeWindow())
		if hwnd == 0 {
			return
		}
		w32.SetTheme(hwnd, enabled)
		w32.SetTitleBarColour(hwnd, titleColour)
		w32.SetTitleTextColour(hwnd, textColour)
		w32.SetBorderColour(hwnd, borderColour)
	})
}