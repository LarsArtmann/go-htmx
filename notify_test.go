package htmx_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/larsartmann/go-htmx"
)

func TestNotificationLevelString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		level htmx.NotificationLevel
		want  string
	}{
		{htmx.LevelSuccess, "success"},
		{htmx.LevelError, "error"},
		{htmx.LevelWarning, "warning"},
		{htmx.LevelInfo, "info"},
	}

	for _, tt := range tests {
		if got := tt.level.String(); got != tt.want {
			t.Errorf("NotificationLevel(%q).String() = %q, want %q", string(tt.level), got, tt.want)
		}
	}
}

func TestToastDetailJSONShape(t *testing.T) {
	t.Parallel()

	encoded, err := json.Marshal(htmx.ToastDetail{Message: "Saved", Kind: "ok"})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	if want := `{"message":"Saved","kind":"ok"}`; string(encoded) != want {
		t.Errorf("ToastDetail JSON = %s, want %s", encoded, want)
	}
}
