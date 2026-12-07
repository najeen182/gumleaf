package strategy

import (
	"testing"
	"time"
)

func TestNextNewest(t *testing.T) {
	at := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	tests := []struct {
		name    string
		current time.Time
		builds  map[string]time.Time
		want    string
	}{
		{"newer build", at(1), map[string]time.Time{"a": at(2), "b": at(3)}, "b"},
		{"nothing newer", at(5), map[string]time.Time{"a": at(2)}, ""},
		{"tie keeps current", at(2), map[string]time.Time{"a": at(2)}, ""},
		{"tie between candidates picks first name", at(1), map[string]time.Time{"b": at(2), "a": at(2)}, "a"},
		{"no current date", time.Time{}, map[string]time.Time{"a": at(1)}, "a"},
		{"no candidates", at(1), nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := NextNewest(tt.current, tt.builds)
			if got != tt.want || found != (tt.want != "") {
				t.Errorf("got %q, %v", got, found)
			}
		})
	}
}
