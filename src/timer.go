package main

import (
	"log"
	"time"

	api "pomodoro-tui/apiclient"
	"pomodoro-tui/tray"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/timer"
	"github.com/gen2brain/beeep"
)

func (m model) startTimerView() (model, tea.Cmd) {
	m.state = timerView
	
	// POST session API
	// Use UTC for timestamps to ensure consistency with database storage
	session := api.FocusSession {
		ID: nil,
		Start: time.Now().UTC(),
		End: nil,
		TaskID: m.tasks[m.selTask].ID,
		Session: m.availSessions[m.selSessionType].Name,
	}
	sessionId, err := m.apiclient.UpsertFocusSession(session)

	if err != nil {
		log.Fatalf("failed to send session data to API: %v", err)
	}

	// save session info on model
	session.ID = &sessionId
	m.session = &session
	
	m.timer = timer.New(m.availSessions[m.selSessionType].Duration)
	beeep.AppName = "pomodoro-tui"

	m.publishTray(tray.Status{
		Active:      true,
		ProjectName: m.projects[m.selProject].Name,
		Remaining:   m.timer.Timeout,
	})

	return m, tea.Batch(m.timer.Init(), m.spinner.Tick)
}

func (m model) updateTimer(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case timer.TickMsg:
		var cmd tea.Cmd
		m.timer, cmd = m.timer.Update(msg)
		m.publishTray(tray.Status{
			Active:      true,
			ProjectName: m.projects[m.selProject].Name,
			Remaining:   m.timer.Timeout,
		})
		return m, cmd
	
	case timer.StartStopMsg:
		var cmd tea.Cmd
		m.timer, cmd = m.timer.Update(msg)
		m.publishTray(tray.Status{
			Active:      true,
			Paused:      !m.timer.Running(),
			ProjectName: m.projects[m.selProject].Name,
			Remaining:   m.timer.Timeout,
		})
		return m, cmd

	case timer.TimeoutMsg:
		return m.stopTimer()

	case tray.ToggleMsg:
		return m, m.timer.Toggle()

	case tea.KeyMsg:
		switch key := msg.String(); key{
		case "backspace", "b":
			return m.stopTimer()
			// Save pomodoro session with API
		case "ctrl+c":
			m.stopTimer()
			return m, tea.Quit
		}
	}

	return m, nil 
}

// focusDescMaxChars is the description cap on the timer (focus) screen.
const focusDescMaxChars = 1500

func (m model) viewTimer() string {
	task := m.tasks[m.selTask]

	s := titleStyle.Render(boldTitleStyle.Render("> " + task.Name)) + "\n\n"
	s += subTextStyle.Render(truncateDescription(task.Description, focusDescMaxChars)) + "\n\n"
	s += timerStyle.Render(spinnerStyle.Render(m.spinner.View() + " ") + m.timer.View() + " remaining...")
	
	if m.timer.Timedout() {
		s = "All done!\n"
	}

	return s
}

func truncateSessionEnd(session *api.FocusSession, duration time.Duration) {
	if session.End == nil {
		return
	}
	if session.End.Sub(session.Start) > duration {
		truncated := session.Start.Add(duration)
		session.End = &truncated
	}
}

func (m model) stopTimer() (model, tea.Cmd) {
	m.timer.Stop()

	// Use UTC for timestamps to ensure consistency with database storage
	now := time.Now().UTC()
	m.session.End = &now
	truncateSessionEnd(m.session, m.availSessions[m.selSessionType].Duration)
	_, err := m.apiclient.UpsertFocusSession(*m.session)
	if err != nil {
		log.Fatalf("failed to send session data to API: %v", err)
	}

	err = beeep.Notify(m.session.Session + " session finished!", "nice work!", "")
	if err != nil {
        	panic(err)
    	}

	err = beeep.Beep(beeep.DefaultFreq, beeep.DefaultDuration)

	m.publishTray(tray.Status{Active: false})

	m.session = nil
	m.lastSessionType = m.selSessionType
	return m.startPostSessionView()
}

func CreateNewSpinner() spinner.Model {
	s := spinner.New()
	s.Spinner = spinner.Jump
	return s
}
