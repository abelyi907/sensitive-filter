package utils

import "fmt"

type StrPipe func(string) string
type StrPipeWithErr func(string) (string, error)

// 字符串处理管道, 所有符合条件的函数都会执行
// 如: str := util.RunStrPipe("hello world", gstr.ToUpper, gstr.Shuffle)
func RunStrPipe(str string, pipe ...StrPipe) string {
	for _, p := range pipe {
		str = p(str)
	}
	return str
}

// 字符串(带错误)处理管道, 所有符合条件的函数都会执行
func RunStrPipeWithErr(str string, pipe ...StrPipeWithErr) (string, error) {
	result := str
	for _, processor := range pipe {
		var err error
		result, err = processor(result)
		if err != nil {
			return "", fmt.Errorf("处理失败：%w", err) // 包装错误，保留调用链
		}
	}
	return result, nil
}

// StringSliceDiff 求两个字符串数组的差集（a - b）
// 返回：存在于a但不存在于b的元素列表（去重）
func StringSliceDiff(a, b []string) []string {
	// 1. 将b数组转为map，用于快速查找
	bMap := make(map[string]struct{}, len(b))
	for _, v := range b {
		bMap[v] = struct{}{}
	}

	// 2. 遍历a，筛选出不在b中的元素（去重）
	diff := make([]string, 0)
	seen := make(map[string]struct{}, len(a)) // 去重用
	for _, v := range a {
		if _, exists := bMap[v]; !exists { // 不在b中
			if _, has := seen[v]; !has { // 未在结果中出现过
				seen[v] = struct{}{}
				diff = append(diff, v)
			}
		}
	}
	return diff
}

// 找出字符串数组中的重复元素，返回重复的值
func FindDuplicateItems(slice []string) []string {
	// 记录元素出现次数
	countMap := make(map[string]int, len(slice))
	for _, item := range slice {
		countMap[item]++
	}

	// 筛选出出现次数 >1 的元素
	duplicates := make([]string, 0)
	for item, count := range countMap {
		if count > 1 {
			duplicates = append(duplicates, item)
		}
	}
	return duplicates
}
