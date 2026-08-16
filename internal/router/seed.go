package router

import (
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/model"
)

// seedData 初始化种子数据：用户、营位、装备、活动、公告。
func seedData(db *gorm.DB, logger *slog.Logger) error {
	hash := func(pwd string) string {
		h, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
		if err != nil {
			logger.Error("seed hash failed", "error", err)
			return ""
		}
		return string(h)
	}

	users := []model.User{
		{Username: "admin", PasswordHash: hash("admin123"), Nickname: "营地管理员", Role: constants.RoleAdmin},
		{Username: "camper1", PasswordHash: hash("cam123456"), Nickname: "露营达人", Role: constants.RoleCustomer, Phone: "13800000001"},
		{Username: "camper2", PasswordHash: hash("cam123456"), Nickname: "星空爱好者", Role: constants.RoleCustomer, Phone: "13800000002"},
		{Username: "camper3", PasswordHash: hash("cam123456"), Nickname: "亲子家庭", Role: constants.RoleCustomer, Phone: "13800000003"},
	}
	if err := db.Create(&users).Error; err != nil {
		return fmt.Errorf("seed users: %w", err)
	}

	campsites := []model.Campsite{
		{Name: "湖畔帐篷营位 A1", AreaType: constants.TypeTent, Area: "湖畔区", DailyPrice: 200, ExtraPersonFee: 50, Facilities: `["power","water"]`, X: 1, Y: 1, Status: constants.CampsiteAvailable, Description: "临近湖边的标准帐篷营位，含电源与水源。"},
		{Name: "湖畔帐篷营位 A2", AreaType: constants.TypeTent, Area: "湖畔区", DailyPrice: 200, ExtraPersonFee: 50, Facilities: `["power","water"]`, X: 2, Y: 1, Status: constants.CampsiteAvailable, Description: "临近湖边的标准帐篷营位。"},
		{Name: "房车营位 B1", AreaType: constants.TypeRV, Area: "房车区", DailyPrice: 400, ExtraPersonFee: 80, Facilities: `["power","water","campfire"]`, X: 1, Y: 2, Status: constants.CampsiteAvailable, Description: "大型房车营位，支持篝火。"},
		{Name: "木屋营位 C1", AreaType: constants.TypeCabin, Area: "森林区", DailyPrice: 600, ExtraPersonFee: 100, Facilities: `["power","water","campfire"]`, X: 2, Y: 2, Status: constants.CampsiteAvailable, Description: "森林木屋，可住 4 人，含篝火设施。"},
	}
	if err := db.Create(&campsites).Error; err != nil {
		return fmt.Errorf("seed campsites: %w", err)
	}

	equipments := []model.Equipment{
		{Name: "双人帐篷", Category: constants.EquipTent, Stock: 20, RentalFee: 80, Status: "available", Description: "防暴雨双人帐篷"},
		{Name: "睡袋", Category: constants.EquipSleepingBag, Stock: 30, RentalFee: 30, Status: "available", Description: "舒适温标睡袋"},
		{Name: "卡式炉套装", Category: constants.EquipCookware, Stock: 15, RentalFee: 50, Status: "available", Description: "卡式炉 + 锅具套装"},
		{Name: "折叠桌椅", Category: constants.EquipTableChair, Stock: 25, RentalFee: 40, Status: "available", Description: "便携折叠桌椅"},
	}
	if err := db.Create(&equipments).Error; err != nil {
		return fmt.Errorf("seed equipments: %w", err)
	}

	now := time.Now()
	activities := []model.Activity{
		{Name: "篝火晚会", ActivityType: "campfire", Location: "湖畔篝火区", Capacity: 30, Fee: 0, StartTime: now.Add(-time.Hour), EndTime: now.Add(5 * time.Hour), Status: "active", Description: "围炉夜话，烤棉花糖。"},
		{Name: "星空观测", ActivityType: "stargazing", Location: "观星台", Capacity: 20, Fee: 0, StartTime: now.Add(-30 * time.Minute), EndTime: now.Add(6 * time.Hour), Status: "active", Description: "天文望远镜观测星空。"},
		{Name: "露天电影", ActivityType: "outdoor_movie", Location: "草坪放映区", Capacity: 50, Fee: 0, StartTime: now.Add(-time.Hour), EndTime: now.Add(3 * time.Hour), Status: "active", Description: "露营主题露天电影。"},
	}
	if err := db.Create(&activities).Error; err != nil {
		return fmt.Errorf("seed activities: %w", err)
	}

	bookings := []model.Booking{
		{BookingNo: "CB202608010001", UserID: users[1].ID, CampsiteID: campsites[0].ID, CheckInDate: "2026-08-01", CheckOutDate: "2026-08-03", Persons: 2, TotalPrice: 400, Status: constants.BookingCompleted},
		{BookingNo: "CB202608050002", UserID: users[2].ID, CampsiteID: campsites[2].ID, CheckInDate: "2026-08-05", CheckOutDate: "2026-08-07", Persons: 3, TotalPrice: 960, Status: constants.BookingConfirmed},
	}
	if err := db.Create(&bookings).Error; err != nil {
		return fmt.Errorf("seed bookings: %w", err)
	}
	logger.Info("seed data created", "users", len(users), "campsites", len(campsites), "equipments", len(equipments), "activities", len(activities))
	return nil
}
