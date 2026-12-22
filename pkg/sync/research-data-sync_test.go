package sync

import (
	"bytes"
	"log/slog"
	"strconv"
	"testing"
	"time"

	rDB "github.com/case-framework/recruitment-list-backend/pkg/db/recruitment-list"
)

func TestApplyMappingTs2Date(t *testing.T) {
	ts := time.Date(2026, time.March, 5, 12, 0, 0, 0, time.Local)

	tests := []struct {
		name      string
		value     string
		want      string
		wantError bool
	}{
		{"timestamp", strconv.FormatInt(ts.Unix(), 10), "2026-Mar-05", false},
		{"timestamp with decimals", strconv.FormatInt(ts.Unix(), 10) + ".000000", "2026-Mar-05", false},
		{"no value", "", "", false},
		{"not a timestamp", "yesterday", "yesterday", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
			defer slog.SetDefault(previous)

			got := applyMapping(rDB.ParticipantInfo{MappingType: rDB.MappingTypeTs2Date}, tt.value)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if hasError := logs.Len() > 0; hasError != tt.wantError {
				t.Errorf("logged an error: %v, want %v (%s)", hasError, tt.wantError, logs.String())
			}
		})
	}
}
