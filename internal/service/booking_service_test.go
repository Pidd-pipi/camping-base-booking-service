package service

import (
	"log/slog"
	"os"
	"testing"

	"gorm.io/gorm"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/model"
	"github.com/ld/campingbase/internal/util"
)

type mockCampsiteRepo struct {
	items map[uint]*model.Campsite
	seq   uint
}

func newMockCampsiteRepo() *mockCampsiteRepo {
	return &mockCampsiteRepo{items: make(map[uint]*model.Campsite)}
}

func (m *mockCampsiteRepo) Create(c *model.Campsite) error {
	m.seq++
	c.ID = m.seq
	m.items[c.ID] = c
	return nil
}
func (m *mockCampsiteRepo) FindByID(id uint) (*model.Campsite, error) {
	if c, ok := m.items[id]; ok {
		cp := *c
		return &cp, nil
	}
	return nil, util.ErrNotFound
}
func (m *mockCampsiteRepo) List(areaType constants.CampsiteType, status string) ([]model.Campsite, error) {
	return nil, nil
}
func (m *mockCampsiteRepo) Update(c *model.Campsite) error { m.items[c.ID] = c; return nil }
func (m *mockCampsiteRepo) Delete(id uint) error           { return nil }
func (m *mockCampsiteRepo) UpdateStatus(id uint, status constants.CampsiteStatus) error {
	return m.UpdateStatusTx(nil, id, status)
}
func (m *mockCampsiteRepo) UpdateStatusTx(tx *gorm.DB, id uint, status constants.CampsiteStatus) error {
	if c, ok := m.items[id]; ok {
		c.Status = status
		return nil
	}
	return util.ErrNotFound
}

func newTestBookingService() (BookingService, *mockCampsiteRepo) {
	repo := newMockCampsiteRepo()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	return NewBookingService(nil, repo, nil, logger), repo
}

func TestBookingServiceCalculatePrice(t *testing.T) {
	svc, repo := newTestBookingService()
	camp := &model.Campsite{DailyPrice: 200, ExtraPersonFee: 80, Status: constants.CampsiteAvailable}
	if err := repo.Create(camp); err != nil {
		t.Fatalf("create campsite failed: %v", err)
	}
	tests := []struct {
		name     string
		checkIn  string
		checkOut string
		persons  int
		want     int
	}{
		{"one day two persons", "2026-08-16", "2026-08-17", 2, 200},
		{"two days two persons", "2026-08-16", "2026-08-18", 2, 400},
		{"two days three persons", "2026-08-16", "2026-08-18", 3, 560},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.CalculatePrice(camp.ID, tt.checkIn, tt.checkOut, tt.persons)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("price=%d, want %d", got, tt.want)
			}
		})
	}
}
