package util

import "testing"

func TestCalcDays(t *testing.T) {
	tests := []struct {
		name     string
		checkIn  string
		checkOut string
		want     int
	}{
		{"one night", "2026-08-01", "2026-08-02", 1},
		{"two nights", "2026-08-01", "2026-08-03", 2},
		{"same day", "2026-08-01", "2026-08-01", 1},
		{"invalid", "bad", "2026-08-02", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalcDays(tt.checkIn, tt.checkOut); got != tt.want {
				t.Errorf("CalcDays(%s,%s) = %d, want %d", tt.checkIn, tt.checkOut, got, tt.want)
			}
		})
	}
}

func TestCalcTotalPrice(t *testing.T) {
	tests := []struct {
		name       string
		daily      int
		extra      int
		persons    int
		base       int
		days       int
		want       int
	}{
		{"base only", 200, 50, 2, 2, 2, 400},
		{"extra person", 200, 50, 4, 2, 2, 600},
		{"zero days", 200, 50, 2, 2, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalcTotalPrice(tt.daily, tt.extra, tt.persons, tt.base, tt.days); got != tt.want {
				t.Errorf("CalcTotalPrice(%d,%d,%d,%d,%d) = %d, want %d", tt.daily, tt.extra, tt.persons, tt.base, tt.days, got, tt.want)
			}
		})
	}
}
