// Package tray contains the logic needed to reflect the current pomodoro
// timer state (current project + remaining time) on an OS-level status
// indicator, such as the macOS menu bar, via a Publisher implementation.
//
// The pure formatting/decision logic lives here so it can be unit tested
// without depending on any real OS integration (cgo, systray, etc). The
// actual OS integration lives in SystrayPublisher (systray_publisher.go).
package tray

import (
	"fmt"
	"time"
)

// idleTitle is shown when there's no active focus session.
const idleTitle = "Pomodoro"

// Status represents the pomodoro state that should be reflected on the
// tray icon/title at a given moment.
type Status struct {
	// Active indicates whether a focus session is currently running (or
	// paused). When false, the tray should show its idle state.
	Active bool
	// Paused indicates whether the active session's timer is paused.
	// Only meaningful when Active is true.
	Paused bool
	// ProjectName is the name of the project currently being worked on.
	ProjectName string
	// Remaining is how much time is left on the current session's timer.
	Remaining time.Duration
}

// ToggleMsg is a tea.Msg sent into the running Bubble Tea program when the
// user requests a pause/resume via the tray's menu.
type ToggleMsg struct{}

// Publisher is implemented by anything that can reflect a Status update on
// an OS-level indicator, and that can be asked to shut itself down.
type Publisher interface {
	// Update reflects the given status (e.g. updates the tray title).
	Update(status Status)
	// Quit tears down the indicator (e.g. removes the tray icon).
	Quit()
}

// NoopPublisher is a Publisher that does nothing. It's the safe default
// for contexts where no real tray integration is wired up (e.g. tests).
type NoopPublisher struct{}

func (NoopPublisher) Update(Status) {}
func (NoopPublisher) Quit()         {}

// FormatTitle renders the text that should be displayed for a given Status.
func FormatTitle(s Status) string {
	if !s.Active || s.ProjectName == "" {
		return idleTitle
	}

	title := fmt.Sprintf("%s - %s", s.ProjectName, formatRemaining(s.Remaining))
	if s.Paused {
		title += " (Paused)"
	}

	return title
}

// formatRemaining renders a duration as MM:SS, clamping negative values to
// zero and rounding to the nearest second.
func formatRemaining(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	d = d.Round(time.Second)

	minutes := int(d / time.Minute)
	seconds := int((d % time.Minute) / time.Second)

	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
