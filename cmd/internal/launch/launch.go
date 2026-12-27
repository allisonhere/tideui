// Package launch is what the demo launcher and the demos agree on: the launcher
// passes its theme to a demo, and the demo knows that quitting goes back.
package launch

import (
	"os"

	"github.com/allisonhere/tideui"
)

const themeEnv = "TIDEUI_DEMO_THEME"

// Env is the environment for a demo opened from the launcher.
func Env(theme tideui.Theme) []string {
	return append(os.Environ(), themeEnv+"="+theme.Name)
}

// Theme is the launcher's theme, or the first of themes if the demo was started
// on its own or does not offer that one.
func Theme(themes []tideui.Theme) tideui.Theme {
	name := os.Getenv(themeEnv)
	for _, theme := range themes {
		if theme.Name == name {
			return theme
		}
	}
	return themes[0]
}

// QuitHint is the footer text for the key that quits a demo.
func QuitHint() string {
	if os.Getenv(themeEnv) != "" {
		return "q back"
	}
	return "q quit"
}
