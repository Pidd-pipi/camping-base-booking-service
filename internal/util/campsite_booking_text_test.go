package util

import (
	"testing"

	"github.com/ld/campingbase/internal/constants"
)

func TestCampsiteTypeAndBookingText(t *testing.T) {
	if !constants.TypeTent.Valid() {
		t.Fatal("TypeTent.Valid() should be true")
	}
	if got := CampsiteTypeText(constants.TypeTent); got != "帐篷营位" {
		t.Fatalf("CampsiteTypeText(tent) = %s, want 帐篷营位", got)
	}
	if got := BookingStatusText(constants.BookingPending); got != "待确认" {
		t.Fatalf("BookingStatusText(pending) = %s, want 待确认", got)
	}
}
