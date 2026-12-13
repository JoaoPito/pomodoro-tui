package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	api "pomodoro-tui/apiclient"
	"pomodoro-tui/tray"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/timer"
)

// stubPublisher is a tray.Publisher test double that records every status
// update it receives, so tests can assert on what would have been shown in
// the OS status bar without touching any real OS/systray integration.
type stubPublisher struct {
	updates []tray.Status
	quit    bool
}

func (s *stubPublisher) Update(status tray.Status) {
	s.updates = append(s.updates, status)
}

func (s *stubPublisher) Quit() {
	s.quit = true
}

func (s *stubPublisher) last() tray.Status {
	if len(s.updates) == 0 {
		return tray.Status{}
	}
	return s.updates[len(s.updates)-1]
}

// focusSessionTestServer returns an httptest server that fulfils the
// /tasks/focus endpoint used by UpsertFocusSession, so startTimerView and
// stopTimer can run without a real API.
func focusSessionTestServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/tasks/get-by-project" {
			json.NewEncoder(w).Encode([]map[string]interface{}{
				{"id": 7, "name": "Some task", "total_time_seconds": 1500},
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id": "3f9e1b3e-1f2a-4b3a-8b3a-2f9e1b3e1f2a",
		})
	}))
}

func newTimerTestModel(apiURL string, pub tray.Publisher) model {
	client := api.NewClient(apiURL, "test-key", "test-device")

	return model{
		apiclient:  client,
		state:      sessionsView,
		projects:   []api.Project{{ID: 1, Name: "Test Project"}},
		tasks:      []api.Task{{ID: 7, Name: "Some task"}},
		selProject: 0,
		selTask:    0,
		availSessions: []sessionType{
			{Name: "work", Duration: 25 * time.Minute},
		},
		selSessionType: 0,
		list:           list.New(nil, list.NewDefaultDelegate(), 0, 0),
		timer:          timer.New(0),
		spinner:        CreateNewSpinner(),
		trayPublisher:  pub,
	}
}

func TestStartTimerView_PublishesActiveStatus(t *testing.T) {
	srv := focusSessionTestServer()
	defer srv.Close()

	pub := &stubPublisher{}
	m := newTimerTestModel(srv.URL, pub)

	m, _ = m.startTimerView()

	if m.state != timerView {
		t.Fatalf("expected state=%d (timerView), got %d", timerView, m.state)
	}

	got := pub.last()
	want := tray.Status{Active: true, ProjectName: "Test Project", Remaining: 25 * time.Minute}
	if got != want {
		t.Errorf("expected status %+v, got %+v", want, got)
	}
}

func TestUpdateTimer_TickPublishesRemainingTime(t *testing.T) {
	srv := focusSessionTestServer()
	defer srv.Close()

	pub := &stubPublisher{}
	m := newTimerTestModel(srv.URL, pub)
	m, _ = m.startTimerView()

	result, _ := m.updateTimer(timer.TickMsg{ID: m.timer.ID()})
	m = result.(model)

	want := 25*time.Minute - time.Second
	if m.timer.Timeout != want {
		t.Fatalf("expected remaining %v, got %v", want, m.timer.Timeout)
	}

	got := pub.last()
	wantStatus := tray.Status{Active: true, ProjectName: "Test Project", Remaining: want}
	if got != wantStatus {
		t.Errorf("expected status %+v, got %+v", wantStatus, got)
	}
}

func TestUpdateTimer_ToggleMsgTogglesTimerAndPublishesPaused(t *testing.T) {
	srv := focusSessionTestServer()
	defer srv.Close()

	pub := &stubPublisher{}
	m := newTimerTestModel(srv.URL, pub)
	m, _ = m.startTimerView()

	if !m.timer.Running() {
		t.Fatal("expected timer to be running right after start")
	}

	result, cmd := m.updateTimer(tray.ToggleMsg{})
	m = result.(model)

	if cmd == nil {
		t.Fatal("expected a command to be returned for ToggleMsg")
	}

	msg := cmd()
	startStopMsg, ok := msg.(timer.StartStopMsg)
	if !ok {
		t.Fatalf("expected timer.StartStopMsg, got %T", msg)
	}

	result, _ = m.updateTimer(startStopMsg)
	m = result.(model)

	if m.timer.Running() {
		t.Fatal("expected timer to be paused after toggling")
	}

	got := pub.last()
	if !got.Paused {
		t.Errorf("expected status.Paused=true, got %+v", got)
	}
}

func TestStopTimer_PublishesIdleStatus(t *testing.T) {
	srv := focusSessionTestServer()
	defer srv.Close()

	pub := &stubPublisher{}
	m := newTimerTestModel(srv.URL, pub)
	m, _ = m.startTimerView()

	m, _ = m.stopTimer()

	if m.state != postSessionView {
		t.Fatalf("expected state=%d (postSessionView), got %d", postSessionView, m.state)
	}
	if m.lastSessionType != m.selSessionType {
		t.Errorf("expected lastSessionType=%d, got %d", m.selSessionType, m.lastSessionType)
	}

	got := pub.last()
	want := tray.Status{Active: false}
	if got != want {
		t.Errorf("expected status %+v, got %+v", want, got)
	}
}

func TestModel_NilTrayPublisherDoesNotPanic(t *testing.T) {
	srv := focusSessionTestServer()
	defer srv.Close()

	m := newTimerTestModel(srv.URL, nil)

	m, _ = m.startTimerView()
	result, _ := m.updateTimer(timer.TickMsg{ID: m.timer.ID()})
	m = result.(model)
	m, _ = m.stopTimer()

	if m.state != postSessionView {
		t.Fatalf("expected state=%d (postSessionView), got %d", postSessionView, m.state)
	}
}

func TestViewTimer_LongDescriptionTruncatedWithEllipsis(t *testing.T) {
	srv := focusSessionTestServer()
	defer srv.Close()

	m := newTimerTestModel(srv.URL, nil)
	m.timer = timer.New(25 * time.Minute)
	longDesc := strings.Repeat("a", 1300) + strings.Repeat("b", 300)
	m.tasks[m.selTask].Description = longDesc

	out := m.viewTimer()
	if !strings.Contains(out, strings.Repeat("a", 1300)+strings.Repeat("b", 200)+"...") {
		t.Errorf("expected description truncated to 1500 chars + \"...\", got:\n%s", out)
	}
	if strings.Contains(out, strings.Repeat("b", 201)) {
		t.Errorf("expected no characters beyond 1500 in the description, got:\n%s", out)
	}
}

func TestViewTimer_ShortDescriptionUnchanged(t *testing.T) {
	srv := focusSessionTestServer()
	defer srv.Close()

	m := newTimerTestModel(srv.URL, nil)
	m.timer = timer.New(25 * time.Minute)
	m.tasks[m.selTask].Description = "short description"

	out := m.viewTimer()
	if !strings.Contains(out, "short description") {
		t.Errorf("expected full short description, got:\n%s", out)
	}
}
