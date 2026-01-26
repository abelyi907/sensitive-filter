package main

import (
	"fmt"
	"time"

	"Server/servers/Check/internal/v1.0/services"
)

func main() {
	// 创建敏感词检查器
	filePath := "D:/abel/mygit/sensitive-check/document/敏感词库.txt"
	checker := services.SensitiveChecker.New()
	// 从文件加载敏感词库
	checker.LoadFromTextFile(filePath)

	// 测试文本
	testText := "这是一个包含色情和暴力内容的文本，涉及信息。"

	for {
		replacedText := checker.Replace(testText, '*')
		fmt.Printf("替换后的文本: %s\n", replacedText)
		time.Sleep(time.Second * 1)
	}

	////testText = strings.Repeat(testText, 2048)
	//fmt.Printf("测试文本长度: %d byte\n", len(testText))

	// 检查是否包含敏感词
	//hasSensitive := checker.Contains(testText)
	//fmt.Printf("文本是否包含敏感词: %v\n", hasSensitive)

	//// 查找所有敏感词
	//foundWords := checker.FindAll(testText)
	//fmt.Printf("找到的敏感词: %v\n", foundWords)

	// 统计开始时间和结束时间，精确到微秒
	//defer func() func() {
	//	time1 := time.Now()
	//	return func() {
	//		duration := time.Since(time1)
	//		fmt.Printf("程序运行时间：%v 微秒\n", duration.Microseconds())
	//	}
	//}()()

	// 替换敏感词

}
