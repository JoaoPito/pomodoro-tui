package main

// This application uses UTC for all timestamps to ensure consistency across
// different timezones. All timestamps stored in the database and sent to
// the API are in UTC. Timezone conversions for display purposes should be
// done explicitly and consistently.

import (
	"log"
	"os"
	"path/filepath"

	api "pomodoro-tui/apiclient"
	"pomodoro-tui/config"
	"pomodoro-tui/tray"

	tea "github.com/charmbracelet/bubbletea"
	"fyne.io/systray"
)

func main() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatalf("unable to resolve executable path: %v", err)
	}
	configPath := filepath.Join(filepath.Dir(exe), "config.json")

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("unable to load config: %v", err)
	}

	client := api.NewClient(cfg.APIUrl, cfg.APIKey, cfg.DeviceName)

	sessions := make([]sessionType, len(cfg.SessionTypes))
	for i, s := range cfg.SessionTypes {
		sessions[i] = sessionType{s.Name, s.Duration()}
	}

	trayPublisher := tray.NewSystrayPublisher()

	m := NewModel(client, sessions, trayPublisher)

	p := tea.NewProgram(m, tea.WithAltScreen())
	trayPublisher.BindProgram(p)

	// systray.Run must be called from the main goroutine: on macOS the
	// underlying Cocoa APIs require the process's main OS thread. onReady
	// runs on its own goroutine (spawned internally by systray), which is
	// where we drive the actual Bubble Tea TUI.
	systray.Run(func() {
		trayPublisher.Init()

		if _, err := p.Run(); err != nil {
			log.Printf("unable to run tui: %v", err)
		}

		// The TUI exited (ctrl+c, or the tray's "Quit" menu item was
		// clicked, which calls p.Quit()). Tear down the tray too so the
		// whole process can exit.
		systray.Quit()
	}, func() {})
}
