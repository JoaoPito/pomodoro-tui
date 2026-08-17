package tray

import (
	"sync"

	"fyne.io/systray"
	tea "github.com/charmbracelet/bubbletea"
)

// SystrayPublisher is a Publisher backed by fyne.io/systray, showing the
// pomodoro status in the OS status bar (e.g. macOS menu bar) and exposing
// a small menu to pause/resume the current session or quit the app.
//
// It must be constructed with NewSystrayPublisher, bound to the running
// tea.Program via BindProgram, and have Init called from within systray's
// onReady callback (see systray.Run).
type SystrayPublisher struct {
	mu        sync.Mutex
	program   *tea.Program
	pauseItem *systray.MenuItem
	quitItem  *systray.MenuItem
}

// NewSystrayPublisher creates a SystrayPublisher ready to be initialized.
func NewSystrayPublisher() *SystrayPublisher {
	return &SystrayPublisher{}
}

// BindProgram registers the Bubble Tea program that the tray menu should
// control (pause/resume the timer, quit the app). It's safe to call this
// before or after Init.
func (s *SystrayPublisher) BindProgram(p *tea.Program) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.program = p
}

// Init sets up the tray icon, title, tooltip and menu items. It must be
// called from systray's onReady callback (i.e. after systray.Run has been
// invoked), since that's the only point at which the underlying native
// tray APIs are ready to be used.
func (s *SystrayPublisher) Init() {
	systray.SetTemplateIcon(generateIcon(), generateIcon())
	systray.SetTitle(FormatTitle(Status{}))
	systray.SetTooltip("pomodoro-tui")

	s.pauseItem = systray.AddMenuItem("Pause", "Pause/resume the current session")
	s.pauseItem.Disable()

	s.quitItem = systray.AddMenuItem("Quit", "Quit pomodoro-tui")

	go func() {
		for range s.pauseItem.ClickedCh {
			s.mu.Lock()
			p := s.program
			s.mu.Unlock()
			if p != nil {
				p.Send(ToggleMsg{})
			}
		}
	}()

	go func() {
		for range s.quitItem.ClickedCh {
			s.mu.Lock()
			p := s.program
			s.mu.Unlock()
			if p != nil {
				p.Quit()
			}
		}
	}()
}

// Update reflects the given status on the tray title and pause/resume menu
// item. Safe to call from any goroutine.
func (s *SystrayPublisher) Update(status Status) {
	systray.SetTitle(FormatTitle(status))

	s.mu.Lock()
	pauseItem := s.pauseItem
	s.mu.Unlock()
	if pauseItem == nil {
		return
	}

	if !status.Active {
		pauseItem.SetTitle("Pause")
		pauseItem.Disable()
		return
	}

	pauseItem.Enable()
	if status.Paused {
		pauseItem.SetTitle("Resume")
	} else {
		pauseItem.SetTitle("Pause")
	}
}

// Quit removes the tray icon and stops its event loop, unblocking
// systray.Run.
func (s *SystrayPublisher) Quit() {
	systray.Quit()
}
