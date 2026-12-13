package apiclient_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pomodoro-tui/apiclient"
)

func TestGetWeekTasksByProject_DecodesTotalTimeSeconds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/tasks/get-by-project" {
			t.Errorf("expected path /tasks/get-by-project, got %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]map[string]interface{}{
			{"id": 1, "name": "with total", "total_time_seconds": 3600},
			{"id": 2, "name": "without total"},
		})
	}))
	defer srv.Close()

	client := apiclient.NewClient(srv.URL, "test-key", "test-device")
	tasks, err := client.GetWeekTasksByProject(1)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].TotalTimeSeconds == nil || *tasks[0].TotalTimeSeconds != 3600 {
		t.Errorf("expected total_time_seconds=3600 for task 1, got %v", tasks[0].TotalTimeSeconds)
	}
	if tasks[1].TotalTimeSeconds != nil {
		t.Errorf("expected nil total_time_seconds for task 2 (field absent), got %d", *tasks[1].TotalTimeSeconds)
	}
}
