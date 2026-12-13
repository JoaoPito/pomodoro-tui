package main

import (
	"log"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	postSessionButtonSelectedStyle = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(hotPink).Foreground(hotPink).Padding(0, 1)
	// Unselected buttons get one extra padding cell on each side (2 total)
	// to account for the selected button's "> " indicator, keeping the row
	// aligned.
	postSessionButtonStyle = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(0, 2)
)

var postSessionOptionLabels = []string{
	"Start another focus session",
	"Start a break session",
	"Choose another task",
	"Mark completed & choose another",
}

const descMaxChars = 300

// truncateDescription caps a description at maxChars, appending "..."
// when the text was cut.
func truncateDescription(s string, maxChars int) string {
	if len(s) > maxChars {
		return s[:maxChars] + "..."
	}
	return s
}

func isBreakSession(s sessionType) bool {
	return strings.Contains(strings.ToLower(s.Name), "break")
}

// focusSessionIndex picks the session type for "start another focus session":
// the type that just finished if it was a focus, otherwise the first focus type.
func focusSessionIndex(m model) int {
	if m.lastSessionType < len(m.availSessions) && !isBreakSession(m.availSessions[m.lastSessionType]) {
		return m.lastSessionType
	}
	for i, s := range m.availSessions {
		if !isBreakSession(s) {
			return i
		}
	}
	return m.lastSessionType
}

// breakSessionIndex picks the first configured break session type.
func breakSessionIndex(m model) int {
	for i, s := range m.availSessions {
		if isBreakSession(s) {
			return i
		}
	}
	return m.lastSessionType
}

func (m model) startPostSessionView() (model, tea.Cmd) {
	m.state = postSessionView
	m.selPostSessionOption = 0

	// Re-fetch the task list so the total time includes the session that just
	// ended. On failure keep the stale list; the total renders as "unknown".
	taskID := m.tasks[m.selTask].ID
	if tasks, err := m.apiclient.GetWeekTasksByProject(m.projects[m.selProject].ID); err == nil {
		m.tasks = tasks
		for i, t := range tasks {
			if t.ID == taskID {
				m.selTask = i
				break
			}
		}
	}

	return m, nil
}

func (m model) updatePostSession(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch key := msg.String(); key {
		case "left", "h":
			if m.selPostSessionOption > 0 {
				m.selPostSessionOption--
			}
		case "right", "l":
			if m.selPostSessionOption < len(postSessionOptionLabels)-1 {
				m.selPostSessionOption++
			}
		case "enter":
			switch m.selPostSessionOption {
			case 0:
				m.selSessionType = focusSessionIndex(m)
				return m.startTimerView()
			case 1:
				m.selSessionType = breakSessionIndex(m)
				return m.startTimerView()
			case 2:
				return m.startTasksView()
			case 3:
				if err := m.apiclient.UpdateTaskCompletion(m.tasks[m.selTask].ID, true); err != nil {
					log.Fatalf("failed to update task completed flag: %v", err)
				}
				return m.startTasksView()
			}
		case "backspace", "b":
			return m.startTasksView()
		case "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}

func postSessionButtons(selected int) string {
	buttons := make([]string, len(postSessionOptionLabels))
	for i, label := range postSessionOptionLabels {
		if i == selected {
			buttons[i] = postSessionButtonSelectedStyle.Render("> " + label)
		} else {
			buttons[i] = postSessionButtonStyle.Render(label)
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, buttons...)
}

func (m model) viewPostSession() string {
	if len(m.tasks) == 0 {
		return ""
	}
	task := m.tasks[m.selTask]

	s := titleStyle.Render(boldTitleStyle.Render("> "+task.Name)) + "\n\n"

	indicators := "Time spent: "
	if task.TotalTimeSeconds != nil {
		total := time.Duration(*task.TotalTimeSeconds) * time.Second
		indicators += total.String()
	} else {
		indicators += "unknown"
	}
	switch m.selPostSessionOption {
	case 0:
		end := time.Now().Add(m.availSessions[focusSessionIndex(m)].Duration)
		indicators += "  ends at " + boldTitleStyle.Render(end.Format("15:04"))
	case 1:
		end := time.Now().Add(m.availSessions[breakSessionIndex(m)].Duration)
		indicators += "  ends at " + boldTitleStyle.Render(end.Format("15:04"))
	}
	s += subTextStyle.Render(indicators) + "\n\n"

	desc := truncateDescription(task.Description, descMaxChars)
	descPanel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lightGray).
		Padding(1, 1)
	if m.width > 0 {
		h, _ := docStyle.GetFrameSize()
		descPanel = descPanel.Width(m.width - h - 4)
	}
	s += descPanel.Render(desc) + "\n\n"

	s += postSessionButtons(m.selPostSessionOption)

	return s
}
