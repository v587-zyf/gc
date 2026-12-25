package utils

import (
	"strconv"
	"time"
)

var Time1970 = time.Date(1970, 1, 1, 0, 0, 0, 0, time.Local)

func GetNowUTC() time.Time {
	return time.Now().UTC()
}

// GetYesterdayUTC
func GetYesterdayUTC() time.Time {
	now := time.Now().UTC()
	yesterday := now.AddDate(0, 0, -1)
	return yesterday
}

// 20240625
func GetYearMonthDay(t time.Time) int {
	date, _ := strconv.Atoi(t.Format("20060102"))
	return date
}

// 202447
func GetYearWeek(t time.Time) int {
	year, week := t.ISOWeek()
	date := year*100 + week
	return date
}

// 20247
func GetYearMonth(t time.Time) int {
	year, month, _ := t.Date()
	date := year*100 + int(month)
	return date
}

// IsLastDayOfMonth 检查时间是否为当月最后一天。
func IsLastDayOfMonth(t time.Time) bool {
	year, month, _ := t.Date()
	lastDayOfMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, t.Location())
	return t.YearDay() == lastDayOfMonth.YearDay()
}

// IsToday 按本地日期判断秒级时间戳是否为今天。
func IsToday(timestamp int64) bool {
	now := time.Now()
	t := time.Unix(timestamp, 0)
	return t.Year() == now.Year() && t.YearDay() == now.YearDay()
}

// IsYesterday 判断给的时间是否为昨天。
func IsYesterday(t time.Time) bool {
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	return t.Year() == yesterday.Year() &&
		t.Month() == yesterday.Month() &&
		t.Day() == yesterday.Day()
}

func IsPreviousDay(t time.Time) bool {
	yesterday := time.Now().Add(-24 * time.Hour)
	return t.Year() < yesterday.Year() ||
		(t.Year() == yesterday.Year() && t.YearDay() <= yesterday.YearDay())
}

// GetTimeByData 按字符串格式解析时间。
func GetTimeByData(dateStr string) (time.Time, error) {
	loc, err := time.LoadLocation("Local")
	if err != nil {
		loc = time.Local
	}
	return time.ParseInLocation("2006-01-02 15:04:05", dateStr, loc)
}

// GetTheDays 获取指定时间到今天的开服天数（含首日）。
func GetTheDays(startTime time.Time) int {
	startTimeZeroTime := GetZeroTime(startTime).Unix()
	nowTime := time.Now()
	nowZeroTime := GetZeroTime(nowTime).Unix()
	openDays := (nowZeroTime-startTimeZeroTime)/(24*60*60) + 1
	return int(openDays)
}

// GetZeroTime 获取0点时间。
func GetZeroTime(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

// GetZeroTimeInt64 获取本地时区0点时间戳。
func GetZeroTimeInt64(t time.Time) int64 {
	return GetZeroTime(t).Unix()
}

// GetDateInt 时间转为int 型(20230101)。
func GetDateInt(t time.Time) int {
	y, m, d := t.Date()
	date := y*10000 + int(m)*100 + d
	return date
}

// GetHourDiffer 获取两个时间相差的小时数；任一解析失败返回 0。
func GetHourDiffer(startTime, endTime string) int64 {
	t1, err := time.ParseInLocation("2006-01-02 15:04:05", startTime, time.Local)
	if err != nil {
		return 0
	}
	t2, err := time.ParseInLocation("2006-01-02 15:04:05", endTime, time.Local)
	if err != nil {
		return 0
	}
	if t1.Before(t2) {
		return (t2.Unix() - t1.Unix()) / 3600
	}
	return 0
}
