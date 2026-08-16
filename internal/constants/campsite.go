package constants

// CampsiteType 营位类型枚举，前后端共享定义（frontend/src/constants/campsite.ts 对应实现）。
type CampsiteType string

const (
	TypeTent  CampsiteType = "tent"
	TypeRV    CampsiteType = "rv"
	TypeCabin CampsiteType = "cabin"
)

func (t CampsiteType) Valid() bool {
	switch t {
	case TypeTent, TypeRV, TypeCabin:
		return true
	}
	return false
}

// CampsiteStatus 营位状态。
type CampsiteStatus string

const (
	CampsiteAvailable  CampsiteStatus = "available"
	CampsiteBooked     CampsiteStatus = "booked"
	CampsiteMaintenance CampsiteStatus = "maintenance"
)
