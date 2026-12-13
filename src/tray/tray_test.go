package tray_test

import (
	"testing"
	"time"

	"pomodoro-tui/tray"
)

func TestFormatTitle_Idle(t *testing.T) {
	got := tray.FormatTitle(tray.Status{Active: false})
	want := "Pomodoro"

	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestFormatTitle_EmptyProjectNameTreatedAsIdle(t *testing.T) {
	got := tray.FormatTitle(tray.Status{Active: true, ProjectName: "", Remaining: 10 * time.Minute})
	want := "Pomodoro"

	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestFormatTitle_ActiveRunning(t *testing.T) {
	tests := []struct {
		name      string
		project   string
		remaining time.Duration
		want      string
	}{
		{
			name:      "twenty five minutes",
			project:   "MeuProjeto",
			remaining: 25 * time.Minute,
			want:      "MeuProjeto - 25:00",
		},
		{
			name:      "one minute thirty seconds",
			project:   "OutroProjeto",
			remaining: time.Minute + 30*time.Second,
			want:      "OutroProjeto - 01:30",
		},
		{
			name:      "sub second rounds up",
			project:   "MeuProjeto",
			remaining: 59*time.Second + 600*time.Millisecond,
			want:      "MeuProjeto - 01:00",
		},
		{
			name:      "zero remaining",
			project:   "MeuProjeto",
			remaining: 0,
			want:      "MeuProjeto - 00:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tray.FormatTitle(tray.Status{
				Active:      true,
				ProjectName: tt.project,
				Remaining:   tt.remaining,
			})

			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestFormatTitle_ActivePaused(t *testing.T) {
	got := tray.FormatTitle(tray.Status{
		Active:      true,
		Paused:      true,
		ProjectName: "MeuProjeto",
		Remaining:   10 * time.Minute,
	})
	want := "MeuProjeto - 10:00 (Paused)"

	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestFormatTitle_ClampsNegativeRemaining(t *testing.T) {
	got := tray.FormatTitle(tray.Status{
		Active:      true,
		ProjectName: "MeuProjeto",
		Remaining:   -5 * time.Second,
	})
	want := "MeuProjeto - 00:00"

	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestNoopPublisher_SatisfiesInterface(t *testing.T) {
	var pub tray.Publisher = tray.NoopPublisher{}

	// Should not panic and should be a no-op.
	pub.Update(tray.Status{Active: true, ProjectName: "X", Remaining: time.Minute})
	pub.Quit()
}
