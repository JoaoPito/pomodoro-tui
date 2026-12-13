package main

import (
	"strings"
	"testing"
	"time"

	api "pomodoro-tui/apiclient"

	"github.com/charmbracelet/bubbles/list"
)

func TestTruncateDescription_ExactlyMaxUnchanged(t *testing.T) {
	s := strings.Repeat("a", descMaxChars)
	if got := truncateDescription(s, descMaxChars); got != s {
		t.Errorf("expected %d-char string unchanged, got %d chars", descMaxChars, len(got))
	}
}

func TestTruncateDescription_OverMaxGetsEllipsis(t *testing.T) {
	s := strings.Repeat("a", descMaxChars+1)
	got := truncateDescription(s, descMaxChars)
	if got != s[:descMaxChars]+"..." {
		t.Errorf("expected first %d chars + \"...\", got %q", descMaxChars, got)
	}
}

func TestTruncateDescription_Empty(t *testing.T) {
	if got := truncateDescription("", descMaxChars); got != "" {
		t.Errorf("expected empty string unchanged, got %q", got)
	}
}

func newSessionsTestModel(desc string) model {
	return model{
		state:      sessionsView,
		projects:   []api.Project{{ID: 1, Name: "Test Project"}},
		tasks:      []api.Task{{ID: 7, Name: "Some task", Description: desc}},
		selProject: 0,
		selTask:    0,
		availSessions: []sessionType{
			{Name: "work", Duration: 25 * time.Minute},
			{Name: "break", Duration: 5 * time.Minute},
		},
		selSessionType: 0,
		list:           list.New(nil, list.NewDefaultDelegate(), 0, 0),
		width:          4000,
		height:         40,
	}
}

func TestViewSessions_LongDescriptionTruncatedWithEllipsis(t *testing.T) {
	longDesc := strings.Repeat("a", 1300) + strings.Repeat("b", 300)
	m := newSessionsTestModel(longDesc)

	out := m.viewSessions()
	if !strings.Contains(out, strings.Repeat("a", 1300)+strings.Repeat("b", 200)+"...") {
		t.Errorf("expected description truncated to 1500 chars + \"...\", got:\n%s", out)
	}
	if strings.Contains(out, strings.Repeat("b", 201)) {
		t.Errorf("expected no characters beyond 1500 in the description, got:\n%s", out)
	}
}

func TestViewSessions_DescriptionBetweenLimitsNotTruncated(t *testing.T) {
	desc := strings.Repeat("a", 450) // over the post-session 300 cap, under the 900 list cap
	m := newSessionsTestModel(desc)

	out := m.viewSessions()
	if !strings.Contains(out, desc) {
		t.Errorf("expected full 450-char description on the list screen, got:\n%s", out)
	}
}

func TestViewSessions_ShortDescriptionUnchanged(t *testing.T) {
	m := newSessionsTestModel("short description")

	out := m.viewSessions()
	if !strings.Contains(out, "short description") {
		t.Errorf("expected full short description, got:\n%s", out)
	}
	if strings.Contains(out, "...") {
		t.Errorf("expected no ellipsis for short description, got:\n%s", out)
	}
}

func TestViewSessions_EmptyDescriptionShowsPlaceholder(t *testing.T) {
	m := newSessionsTestModel("")

	out := m.viewSessions()
	if !strings.Contains(out, "(no description)") {
		t.Errorf("expected '(no description)' placeholder, got:\n%s", out)
	}
}
