package services

import (
	"bufio"
	"log"
	"os"
	"strings"
	"time"
	"unicode"
)

// 字典树节点
type TrieNode struct {
	children map[rune]*TrieNode
	isEnd    bool
}

// 敏感词检查器
type SensitiveWordChecker struct {
	root *TrieNode
}

var SensitiveChecker *SensitiveWordChecker

// 创建新的敏感词检查器
func (swc *SensitiveWordChecker) New() *SensitiveWordChecker {
	return &SensitiveWordChecker{
		root: &TrieNode{
			children: make(map[rune]*TrieNode),
			isEnd:    false,
		},
	}
}

// 添加敏感词到字典树
func (swc *SensitiveWordChecker) Insert(word string) {
	node := swc.root
	word = strings.TrimSpace(strings.ToLower(word))
	if word == "" {
		return
	}

	for _, char := range word {
		if _, exists := node.children[char]; !exists {
			node.children[char] = &TrieNode{
				children: make(map[rune]*TrieNode),
				isEnd:    false,
			}
		}
		node = node.children[char]
	}
	node.isEnd = true
}

// 检查文本是否包含敏感词
func (swc *SensitiveWordChecker) Contains(text string) bool {
	text = strings.ToLower(text)
	runes := []rune(text)

	for i := 0; i < len(runes); i++ {
		node := swc.root
		j := i

		for j < len(runes) {
			char := runes[j]
			if child, exists := node.children[char]; exists {
				node = child
				if node.isEnd {
					return true
				}
				j++
			} else {
				break
			}
		}
	}

	return false
}

// 找到文本中所有的敏感词
func (swc *SensitiveWordChecker) FindAll(text string) []string {
	var foundWords []string
	text = strings.ToLower(text)
	runes := []rune(text)

	for i := 0; i < len(runes); i++ {
		node := swc.root
		j := i
		var matchedRunes []rune

		for j < len(runes) {
			char := runes[j]
			if child, exists := node.children[char]; exists {
				node = child
				matchedRunes = append(matchedRunes, char)
				if node.isEnd {
					foundWords = append(foundWords, string(matchedRunes))
					break
				}
				j++
			} else {
				break
			}
		}
	}

	return foundWords
}

// 从文件加载敏感词列表，每行一个敏感词
func (swc *SensitiveWordChecker) LoadFromFile(filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer func(file *os.File) {
		err = file.Close()
		if err != nil {

		}
	}(file)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) != "" {
			swc.Insert(line)
		}
	}

	return scanner.Err()
}

// 敏感词替换，将敏感词替换为指定字符
func (swc *SensitiveWordChecker) Replace(text string, replacement rune) string {
	runes := []rune(text)
	textLen := len(runes)
	i := 0

	for i < textLen {
		node := swc.root
		j := i
		matchStart := i
		var matchedRunes []rune

		for j < textLen {
			char := unicode.ToLower(runes[j])
			if child, exists := node.children[char]; exists {
				node = child
				matchedRunes = append(matchedRunes, runes[j])
				if node.isEnd {
					// 找到敏感词，进行替换
					for k := matchStart; k < j+1; k++ {
						runes[k] = replacement
					}
					i = j + 1
					break
				}
				j++
			} else {
				i++
				break
			}
		}

		if j >= textLen {
			i++
		}
	}

	return string(runes)
}

// 从文本文件中加载敏感词库,监察库中的内容有变化时，重新加载
func (swc *SensitiveWordChecker) LoadFromTextFile(filepath string) {
	err := swc.LoadFromFile(filepath)
	if err != nil {
		log.Printf("加载敏感词库失败: %v\n", err)
		return
	}
	// 监控词库变化，若词库有变化，则重新加载
	go func() {
		for {
			fileInfo, err := os.Stat(filepath)
			if err != nil {
				log.Printf("无法获取文件信息: %v\n", err)
				continue
			}
			modTime := fileInfo.ModTime()
			time.Sleep(time.Second * 2)
			newFileInfo, err := os.Stat(filepath)
			if err != nil {
				log.Printf("无法获取文件信息: %v\n", err)
				continue
			}
			newModTime := newFileInfo.ModTime()
			if modTime != newModTime {
				log.Println("敏感词库已更新，重新加载词库...")
				// 复制一颗树出来，加载完成后，再赋给原树，避免加载过程中出现错误，防止并发访问
				swcNew := SensitiveChecker.New()
				err = swcNew.LoadFromFile(filepath)
				if err != nil {
					log.Printf("加载敏感词库变化后重新加载失败: %v\n", err)
					continue
				}
				// 赋给原树
				swc = swcNew
			}
		}
	}()

}
