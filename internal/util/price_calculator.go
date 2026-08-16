package util

import "time"

// price_calculator.go 营位费 + 人数附加费计算（前端 priceCalculator.ts 对应）。
// CalcDays 计算入住天数（退房日不计费，最少 1 天）。
func CalcDays(checkIn, checkOut string) int {
	in, err1 := time.Parse("2006-01-02", checkIn)
	out, err2 := time.Parse("2006-01-02", checkOut)
	if err1 != nil || err2 != nil {
		return 1
	}
	days := int(out.Sub(in).Hours() / 24)
	if days < 1 {
		return 1
	}
	return days
}

// CalcTotalPrice 计算总价 = 每日价 * 天数 + 超员附加费 * 超员人数 * 天数。
func CalcTotalPrice(dailyPrice, extraPersonFee, persons, basePersons int, days int) int {
	total := dailyPrice * days
	if persons > basePersons {
		total += extraPersonFee * (persons - basePersons) * days
	}
	if total < 0 {
		return 0
	}
	return total
}
