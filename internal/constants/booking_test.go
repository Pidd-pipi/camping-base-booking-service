package constants

import "testing"

func TestCanBookingTransition(t *testing.T) {
	tests := []struct {
		name string
		from BookingStatus
		to   BookingStatus
		want bool
	}{
		{"pending to confirmed", BookingPending, BookingConfirmed, true},
		{"pending to cancelled", BookingPending, BookingCancelled, true},
		{"confirmed to checked_in", BookingConfirmed, BookingCheckedIn, true},
		{"checked_in to completed", BookingCheckedIn, BookingCompleted, true},
		{"completed to cancelled", BookingCompleted, BookingCancelled, false},
		{"cancelled to confirmed", BookingCancelled, BookingConfirmed, false},
	}
	for _, tt := range tests {
		if got := CanBookingTransition(tt.from, tt.to); got != tt.want {
			t.Errorf("CanBookingTransition(%s,%s) = %v, want %v", tt.from, tt.to, got, tt.want)
		}
	}
}

func TestCampsiteTypeValid(t *testing.T) {
	tests := []struct {
		t    CampsiteType
		want bool
	}{
		{TypeTent, true},
		{TypeRV, true},
		{TypeCabin, true},
		{"glamping", false},
	}
	for _, tt := range tests {
		if got := tt.t.Valid(); got != tt.want {
			t.Errorf("CampsiteType(%s).Valid() = %v, want %v", tt.t, got, tt.want)
		}
	}
}
