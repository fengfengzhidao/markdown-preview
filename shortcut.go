package main

// CreateStartMenuShortcut creates or refreshes the Start Menu shortcut and
// re-enables automatic maintenance on launch.
func (s *AppService) CreateStartMenuShortcut() error {
	if _, err := s.settings.setShortcutOptOut(false); err != nil {
		return err
	}
	return s.createStartMenuShortcut()
}

// RemoveStartMenuShortcut deletes the shortcut and stops recreating it.
func (s *AppService) RemoveStartMenuShortcut() error {
	if _, err := s.settings.setShortcutOptOut(true); err != nil {
		return err
	}
	return s.removeStartMenuShortcut()
}

func (s *AppService) HasStartMenuShortcut() bool {
	return s.hasStartMenuShortcut()
}

// ensureStartMenuShortcut keeps the shortcut present unless the user opted out.
func (s *AppService) ensureStartMenuShortcut() {
	if s.settings.get().ShortcutOptOut {
		return
	}
	_ = s.createStartMenuShortcut()
}