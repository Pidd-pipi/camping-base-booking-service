package constants

// EquipmentCategory 装备类别。
type EquipmentCategory string

const (
	EquipTent        EquipmentCategory = "tent"
	EquipSleepingBag EquipmentCategory = "sleeping_bag"
	EquipCookware    EquipmentCategory = "cookware"
	EquipTableChair  EquipmentCategory = "table_chair"
)

// RentalStatus 装备租赁状态枚举，前后端共享定义（frontend/src/constants/equipment.ts 对应实现）。
type RentalStatus string

const (
	RentalRented   RentalStatus = "rented"
	RentalReturned RentalStatus = "returned"
	RentalDamaged  RentalStatus = "damaged"
)

func (s RentalStatus) Valid() bool {
	switch s {
	case RentalRented, RentalReturned, RentalDamaged:
		return true
	}
	return false
}
