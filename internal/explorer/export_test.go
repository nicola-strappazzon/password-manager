package explorer

// SetColor overrides terminal color detection for tests and returns a
// function that restores it.
func SetColor(enabled bool) (restore func()) {
	previous := color
	color = func() bool { return enabled }
	return func() { color = previous }
}
