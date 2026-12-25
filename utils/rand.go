package utils

import (
	"math"
	"math/rand"
	"sort"
)

// RandWeightByMap 按权重随机返回 key；权重和 <= 0 时返回 -1。
// 遍历按 key 排序，保证同随机种子下结果确定。
func RandWeightByMap(randData map[int]int) int {
	keys := make([]int, 0, len(randData))
	sum := 0
	for k, v := range randData {
		if v <= 0 {
			continue
		}
		keys = append(keys, k)
		sum += v
	}
	if sum <= 0 {
		return -1
	}
	sort.Ints(keys)
	randNum := rand.Intn(sum)
	count := 0
	for _, k := range keys {
		count += randData[k]
		if randNum < count {
			return k
		}
	}
	return -1
}

func RandSeq(n int) string {
	if n <= 0 {
		return ""
	}
	var letters = []rune("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

// RoundFloat 将 f 四舍五入到小数点后 n 位。
func RoundFloat(f float64, n int) float64 {
	shift := math.Pow(10, float64(n))
	return math.Round(f*shift) / shift
}

func RoundUp(num float64, places int) float64 {
	shift := math.Pow(10, float64(places))
	return math.Ceil(num*shift) / shift
}

// RandomWithAll 返回 [min, max] 内的随机整数。
func RandomWithAll(min, max int) int64 {
	if max < min {
		return int64(min)
	}
	return int64(rand.Intn(max-min+1) + min)
}

// RandomWithMin 返回 [min, max) 内的随机整数。
func RandomWithMin(min, max int) int64 {
	if max <= min {
		return int64(min)
	}
	return int64(rand.Intn(max-min) + min)
}

// RandomWithMax 返回 (min, max] 内的随机整数。
func RandomWithMax(min, max int) int64 {
	if max <= min {
		return int64(max)
	}
	return int64(rand.Intn(max-min) + min + 1)
}

// RandomWithNo 返回 (min, max) 内的随机整数；区间为空时返回 min。
func RandomWithNo(min, max int) int64 {
	if max-min <= 1 {
		return int64(min)
	}
	return int64(rand.Intn(max-min-1) + min + 1)
}
