package utils

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// 获取上一周的开始时间和结束时间,返回YYYY-mm-dd HH:MM:SS格式的字符串
func GetLastWeekStartEnd() (startTime, endTime string) {
	startTime = gtime.Now().StartOfWeek().AddDate(0, 0, -6).Format("Y-m-d 00:00:00")
	endTime = gtime.NewFromStr(startTime).AddDate(0, 0, 6).Format("Y-m-d 23:59:59")
	return
}

// 获取上一周的开始时间和结束时间,返回YYYY-mm-dd HH:MM:SS格式的字符串
func GetThisWeekStartEnd() (startTime, endTime string) {
	startTime = gtime.Now().StartOfWeek().Format("Y-m-d 00:00:00")
	endTime = gtime.NewFromStr(startTime).AddDate(0, 0, 6).Format("Y-m-d 23:59:59")
	return
}

// 获取上一周的开始时间和结束时间,返回YYYY-mm-dd HH:MM:SS格式的字符串
func GetThisMonthStartEnd() (startTime, endTime string) {
	startTime = gtime.Now().StartOfMonth().Format("Y-m-d 00:00:00")
	endTime = gtime.NewFromStr(startTime).AddDate(0, 0, 6).Format("Y-m-d 23:59:59")
	return
}

// 获取今天的开始时间和结束时间,返回YYYY-mm-dd HH:MM:SS格式的字符串
func GetThisDayStartEnd() (startTime, endTime string) {
	startTime = gtime.Now().StartOfDay().Format("Y-m-d 00:00:00")
	endTime = gtime.NewFromStr(startTime).AddDate(0, 0, 6).Format("Y-m-d 23:59:59")
	return
}
