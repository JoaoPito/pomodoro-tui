package main

import (
	api "pomodoro-tui/apiclient"
	"pomodoro-tui/tray"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/timer"
	"github.com/charmbracelet/bubbles/spinner"
	"time"
)

const (
	projectsView uint = iota
	tasksView
	sessionsView
	timerView
	newTaskView
	deleteTaskView
	postSessionView
)

type sessionType struct { 
	Name 		string
	Duration 	time.Duration
}

type model struct {
	state 		uint
	apiclient 	*api.Client

	projects 	[]api.Project
	tasks 		[]api.Task

	selProject 	int
	selTask 	int	
	selSessionType 	int	
	lastSessionType	int
	selPostSessionOption	int
	session 	*api.FocusSession

	list 		list.Model
	timer		timer.Model
	spinner		spinner.Model
	newTaskForm	newTaskForm	

	availSessions 	[]sessionType

	trayPublisher	tray.Publisher

	width 		int
	height 		int
}

func NewModel(apiClient *api.Client, sessions []sessionType, trayPublisher tray.Publisher) model {
	m := model{
		apiclient: apiClient,
		state: projectsView,
		projects: nil,
		tasks: nil,
		selProject: 0,
		selTask: 0,
		selSessionType: 0,
		session: nil,
		list: list.New(nil, list.NewDefaultDelegate(), 0, 0),
		timer: timer.New(0),
		spinner: CreateNewSpinner(),
		newTaskForm: CreateNewTaskForm(),
		availSessions: sessions,
		trayPublisher: trayPublisher,
	}
	m, _ = m.startProjectsView()
	return m
}

// publishTray forwards a status update to the tray publisher, if one is
// configured. It's a no-op when trayPublisher is nil, so models built
// directly as struct literals (e.g. in tests) remain safe to use.
func (m model) publishTray(status tray.Status) {
	if m.trayPublisher != nil {
		m.trayPublisher.Update(status)
	}
}

func (m model) Init() tea.Cmd {
	return nil 
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if sz, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = sz.Width
		m.height = sz.Height
	}

	// The tray's pause/resume menu item is only meaningful while a session
	// is actively running; ignore it in every other screen.
	if _, ok := msg.(tray.ToggleMsg); ok && m.state != timerView {
		return m, nil
	}

	switch m.state {
	case projectsView:
		return m.updateProjects(msg)
	case tasksView:
		return m.updateTasks(msg)
	case sessionsView:
		return m.updateSessions(msg)
	case timerView:
		return m.updateTimer(msg)
	case newTaskView:
		return m.updateNewTask(msg)
	case deleteTaskView:
		return m.updateDeleteTask(msg)
	case postSessionView:
		return m.updatePostSession(msg)
	}

	return m, nil
}
