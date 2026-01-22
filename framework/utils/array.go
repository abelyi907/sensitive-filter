package utils

import (
	"strings"

	"github.com/gogf/gf/v2/util/gconv"
)

func UintInArray(reqUint uint, desUint []uint) bool {
	for _, u := range desUint {
		if reqUint == u {
			return true
		}
	}
	return false
}

func SplitToUintSlice(s string, sep string) []uint {
	var rsp []uint
	strList := strings.Split(s, sep)
	for _, str := range strList {
		rsp = append(rsp, gconv.Uint(str))
	}
	return rsp
}

func IntInArray(reqUint int, desUint []int) bool {
	for _, u := range desUint {
		if reqUint == u {
			return true
		}
	}
	return false
}

// 根据数组排序
func SortByArray(sort []int, dataList []map[string]any, sortField string) []map[string]any {
	m := gconv.Maps(dataList)
	var result []map[string]any
	for _, s := range sort {
		for _, d := range m {
			if s == gconv.Int(d[sortField]) {
				result = append(result, d)
			}
		}
	}

	// 把没有排序的数据加进去
	for _, v := range m {
		if !IntInArray(gconv.Int(v[sortField]), gconv.Ints(sort)) {
			result = append(result, v)
		}
	}

	return result
}
