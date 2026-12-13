package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	api "pomodoro-tui/apiclient"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/timer"
	tea "github.com/charmbracelet/bubbletea"
)

// postSessionTestServer serves the endpoints touched by the post-session
// screen: /tasks/focus (session upsert), /tasks/get-by-project (task list
// with totals) and /tasks/completed (mark done).
func postSessionTestServer(tasksResponse string, onCompleted func()) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/tasks/focus":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id": "3f9e1b3e-1f2a-4b3a-8b3a-2f9e1b3e1f2a",
			})
		case "/tasks/get-by-project":
			w.Write([]byte(tasksResponse))
		case "/tasks/completed":
			if onCompleted != nil {
				onCompleted()
			}
			json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "id": 7})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func newPostSessionTestModel(apiURL string) model {
	client := api.NewClient(apiURL, "test-key", "test-device")

	return model{
		apiclient:  client,
		state:      timerView,
		projects:   []api.Project{{ID: 1, Name: "Test Project"}},
		tasks:      []api.Task{{ID: 7, Name: "Some task"}},
		selProject: 0,
		selTask:    0,
		availSessions: []sessionType{
			{Name: "work", Duration: 25 * time.Minute},
			{Name: "break", Duration: 5 * time.Minute},
		},
		selSessionType:  0,
		lastSessionType: 0,
		list:            list.New(nil, list.NewDefaultDelegate(), 0, 0),
		timer:           timer.New(0),
		spinner:         CreateNewSpinner(),
	}
}

func enterKey() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyEnter}
}

func keyMsg(k tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg{Type: k}
}

func TestStopTimer_GoesToPostSessionView(t *testing.T) {
	srv := postSessionTestServer(`[{"id":7,"name":"Some task"}]`, nil)
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startTimerView()
	m, _ = m.stopTimer()

	if m.state != postSessionView {
		t.Fatalf("expected state=%d (postSessionView), got %d", postSessionView, m.state)
	}
	if m.lastSessionType != 0 {
		t.Errorf("expected lastSessionType=0, got %d", m.lastSessionType)
	}

	out := m.viewPostSession()
	for _, label := range postSessionOptionLabels {
		if !strings.Contains(out, label) {
			t.Errorf("expected view to contain button %q, got:\n%s", label, out)
		}
	}
	if !strings.Contains(out, "> "+postSessionOptionLabels[0]) {
		t.Errorf("expected selected button to show '> ' indicator, got:\n%s", out)
	}
}

func TestUpdateTimer_BackspaceGoesToPostSessionView(t *testing.T) {
	srv := postSessionTestServer(`[{"id":7,"name":"Some task"}]`, nil)
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startTimerView()

	result, _ := m.updateTimer(keyMsg(tea.KeyBackspace))
	m = result.(model)

	if m.state != postSessionView {
		t.Fatalf("expected state=%d (postSessionView), got %d", postSessionView, m.state)
	}
}

func TestStartPostSessionView_DefaultSelectionIsFirstOption(t *testing.T) {
	// Return tasks in an order where task 7 is second, to verify the
	// selection is re-pointed by task ID after the re-fetch.
	srv := postSessionTestServer(`[{"id":8,"name":"Other"},{"id":7,"name":"Some task","total_time_seconds":3600}]`, nil)
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startPostSessionView()

	if m.state != postSessionView {
		t.Fatalf("expected state=%d (postSessionView), got %d", postSessionView, m.state)
	}
	if m.selPostSessionOption != 0 {
		t.Errorf("expected default option 0, got %d", m.selPostSessionOption)
	}
	if m.selTask != 1 || m.tasks[m.selTask].ID != 7 {
		t.Errorf("expected selTask re-pointed to task 7, got index %d (id %d)", m.selTask, m.tasks[m.selTask].ID)
	}
}

func TestUpdatePostSession_LeftRightMovesSelectionWithClamp(t *testing.T) {
	srv := postSessionTestServer(`[{"id":7,"name":"Some task"}]`, nil)
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startPostSessionView()

	move := func(k tea.KeyType) model {
		result, _ := m.updatePostSession(keyMsg(k))
		return result.(model)
	}

	m = move(tea.KeyLeft) // clamped at 0
	if m.selPostSessionOption != 0 {
		t.Fatalf("expected clamp at 0, got %d", m.selPostSessionOption)
	}
	m = move(tea.KeyRight)
	m = move(tea.KeyRight)
	if m.selPostSessionOption != 2 {
		t.Fatalf("expected option 2, got %d", m.selPostSessionOption)
	}
	m = move(tea.KeyRight)
	m = move(tea.KeyRight) // clamped at 3
	if m.selPostSessionOption != 3 {
		t.Fatalf("expected clamp at 3, got %d", m.selPostSessionOption)
	}
	m = move(tea.KeyLeft)
	if m.selPostSessionOption != 2 {
		t.Fatalf("expected option 2 after left, got %d", m.selPostSessionOption)
	}
}

func TestUpdatePostSession_EnterFocusStartsTimer(t *testing.T) {
	srv := postSessionTestServer(`[{"id":7,"name":"Some task"}]`, nil)
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startPostSessionView()

	result, _ := m.updatePostSession(enterKey())
	m = result.(model)

	if m.state != timerView {
		t.Fatalf("expected state=%d (timerView), got %d", timerView, m.state)
	}
	if m.selSessionType != 0 {
		t.Errorf("expected focus session type 0 (work), got %d", m.selSessionType)
	}
}

func TestUpdatePostSession_EnterBreakStartsTimer(t *testing.T) {
	srv := postSessionTestServer(`[{"id":7,"name":"Some task"}]`, nil)
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startPostSessionView()
	m.selPostSessionOption = 1

	result, _ := m.updatePostSession(enterKey())
	m = result.(model)

	if m.state != timerView {
		t.Fatalf("expected state=%d (timerView), got %d", timerView, m.state)
	}
	if m.selSessionType != 1 {
		t.Errorf("expected break session type 1 (break), got %d", m.selSessionType)
	}
}

func TestUpdatePostSession_ChooseAnotherTaskGoesToTasksView(t *testing.T) {
	srv := postSessionTestServer(`[{"id":7,"name":"Some task"}]`, nil)
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startPostSessionView()
	m.selPostSessionOption = 2

	result, _ := m.updatePostSession(enterKey())
	m = result.(model)

	if m.state != tasksView {
		t.Fatalf("expected state=%d (tasksView), got %d", tasksView, m.state)
	}
}

func TestUpdatePostSession_CompleteTaskThenChooseAnother(t *testing.T) {
	completedCalled := false
	srv := postSessionTestServer(`[{"id":7,"name":"Some task"}]`, func() { completedCalled = true })
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startPostSessionView()
	m.selPostSessionOption = 3

	result, _ := m.updatePostSession(enterKey())
	m = result.(model)

	if !completedCalled {
		t.Error("expected PATCH /tasks/completed to be called")
	}
	if m.state != tasksView {
		t.Fatalf("expected state=%d (tasksView), got %d", tasksView, m.state)
	}
}

func TestViewPostSession_IndicatorsLine(t *testing.T) {
	srv := postSessionTestServer(`[{"id":7,"name":"Some task","total_time_seconds":3600,"description":"do things"}]`, nil)
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startPostSessionView()

	out := m.viewPostSession()
	if !strings.Contains(out, "Time spent: 1h0m0s") {
		t.Errorf("expected 'Time spent: 1h0m0s', got:\n%s", out)
	}
	if !strings.Contains(out, "ends at") {
		t.Errorf("expected 'ends at' prediction on option 0, got:\n%s", out)
	}
	if !strings.Contains(out, "do things") {
		t.Errorf("expected description in the box, got:\n%s", out)
	}
	if strings.Contains(out, "What next?") || strings.Contains(out, "Total time spent") {
		t.Errorf("expected no legacy list title/labels, got:\n%s", out)
	}

	m.selPostSessionOption = 1
	if out = m.viewPostSession(); !strings.Contains(out, "ends at") {
		t.Errorf("expected 'ends at' prediction on option 1, got:\n%s", out)
	}

	m.selPostSessionOption = 2
	if out = m.viewPostSession(); strings.Contains(out, "ends at") {
		t.Errorf("expected no 'ends at' on option 2, got:\n%s", out)
	}
}

func TestViewPostSession_TotalUnknownWhenFieldMissing(t *testing.T) {
	srv := postSessionTestServer(`[{"id":7,"name":"Some task"}]`, nil)
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startPostSessionView()

	if out := m.viewPostSession(); !strings.Contains(out, "Time spent: unknown") {
		t.Errorf("expected 'Time spent: unknown' for missing total, got:\n%s", out)
	}
}

func TestViewPostSession_DescriptionTruncatedAt300Chars(t *testing.T) {
	longDesc := strings.Repeat("a", 250) + strings.Repeat("b", 200)
	srv := postSessionTestServer(`[{"id":7,"name":"Some task","description":"`+longDesc+`"}]`, nil)
	defer srv.Close()

	m := newPostSessionTestModel(srv.URL)
	m, _ = m.startPostSessionView()

	out := m.viewPostSession()
	if !strings.Contains(out, strings.Repeat("a", 250)+strings.Repeat("b", 50)+"...") {
		t.Errorf("expected description truncated to 300 chars + \"...\", got:\n%s", out)
	}
	if strings.Contains(out, strings.Repeat("b", 51)) {
		t.Errorf("expected no characters beyond 300 in the description, got:\n%s", out)
	}
}
