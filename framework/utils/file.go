package utils

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/encoding/gcharset"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/nwaples/rardecode/v2"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
	"strings"

	"io"
	"os"
	"path/filepath"
)

// 解压文件
func UnCompress(compressFile string, destDir string) error {
	ext := filepath.Ext(compressFile)
	if strings.ToLower(ext) == ".rar" {
		return unRar(compressFile, destDir)
	}
	return unzip(compressFile, destDir)
}

func unRar(zipFile string, destDir string) error {
	// 打开RAR文件
	file, err := os.Open(zipFile)
	defer func(file *os.File) {
		err = file.Close()
		if err != nil {
			_ = fmt.Errorf("无法关闭RAR文件:%s", err.Error())
		}
	}(file)
	if err != nil {
		return fmt.Errorf("无法打开RAR文件:%s", err.Error())
	}

	// 创建输出目录
	err = os.MkdirAll(destDir, 0755)

	if err != nil {
		return fmt.Errorf("无法创建输出目录:%s", err.Error())
	}
	err = gfile.Chmod(destDir, 0755)
	if err != nil {
		return fmt.Errorf("无法修改输出目录权限:%s", err.Error())
	}
	// 创建RAR文件解码器
	archive, err := rardecode.NewReader(file)

	if err != nil {
		return fmt.Errorf("无法创建RAR文件解码器:%s", err.Error())
	}

	// 遍历RAR文件中的文件
	for {
		// 读取RAR文件中的下一个文件
		header, err := archive.Next()
		if err != nil {
			break
		}

		// 创建输出文件
		extractedFilePath := filepath.Join(destDir, header.Name)
		extractedFile, err := os.Create(extractedFilePath)
		defer func(extractedFile *os.File) {
			err := extractedFile.Close()
			if err != nil {
				_ = fmt.Errorf("无法关闭输出文件:%s", err.Error())
			}
		}(extractedFile)
		if err != nil {
			return fmt.Errorf("无法创建输出文件:%s", err.Error())
		}

		// 将RAR文件中的内容复制到输出文件
		_, err = io.Copy(extractedFile, archive)
		if err != nil {
			return fmt.Errorf("无法解压文件:%s", err.Error())
		}
	}

	return nil
}

func unzip(zipFile string, destDir string) error {

	// 打开ZIP文件
	r, err := zip.OpenReader(zipFile)
	defer func(r *zip.ReadCloser) {
		err = r.Close()
		if err != nil {
			_ = fmt.Errorf("无法关闭ZIP文件:%s", err.Error())
		}
	}(r)
	if err != nil {
		return fmt.Errorf("无法打开ZIP文件:%s", err.Error())

	}

	// 创建输出目录
	err = os.MkdirAll(destDir, 0755)
	if err != nil {
		return fmt.Errorf("无法创建输出目录:%s", err.Error())
	}

	// 遍历ZIP文件中的文件
	for _, file := range r.File {
		// 打开ZIP文件中的文件
		zippedFile, err := file.Open()
		if err != nil {
			_ = zippedFile.Close()
			return fmt.Errorf("无法打开ZIP文件中的文件:%s", err.Error())
		}

		// 创建输出文件
		extractedFilePath := filepath.Join(destDir, file.Name)
		extractedFile, err := os.Create(extractedFilePath)

		if err != nil {
			_ = extractedFile.Close()
			return fmt.Errorf("无法创建输出文件:%s", err.Error())
		}

		// 将ZIP文件中的内容复制到输出文件
		_, err = io.Copy(extractedFile, zippedFile)
		_ = zippedFile.Close()
		_ = extractedFile.Close()
		if err != nil {
			return fmt.Errorf("无法解压文件:%s", err.Error())
		}
	}
	return nil
}

// 正则替换文件内容
func RegexReplaceContent(file string, pattern, new string) error {
	if !gfile.IsFile(file) {
		return fmt.Errorf("文件不存在:%s", file)
	}
	content := gfile.GetContents(file)
	rsp, err := gregex.ReplaceString(pattern, new, content)
	if err != nil {
		return fmt.Errorf("替换失败:%s", err.Error())
	}
	return gfile.PutContents(file, rsp)
}

// 通过正则获取内容(文件)(括号中的内容)
func RegexKuoHaoGetContent(file, pattern string) string {
	cIni := gfile.GetContents(file)
	if cIni == "" {
		return ""
	}
	result, _ := gregex.MatchString(pattern, cIni)
	if len(result) > 1 {
		return result[1]
	}
	return ""
}

// 通过正则获取内容(字符串)(括号中的内容)
func RegexKuoHao(origin, pattern string) string {
	result, _ := gregex.MatchString(pattern, origin)
	if len(result) > 1 {
		return result[1]
	}
	return ""
}

// 通过正则获取内容(括号中的内容)
func RegexGetContent(file, pattern string) string {
	cIni := gfile.GetContents(file)
	if cIni == "" {
		return ""
	}
	result, _ := gregex.MatchString(pattern, cIni)
	return result[0]
}

func UTF8ToGBK3(s string) ([]byte, error) {
	reader := transform.NewReader(bytes.NewReader([]byte(s)), simplifiedchinese.GBK.NewEncoder())
	result, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func UTF8ToGBK(s string) ([]byte, error) {
	rsp, err := gcharset.Convert("GBK", "UTF-8", s)
	if err != nil {
		return nil, err
	}
	return []byte(rsp), nil
}

// 创建一个GBK编码文件
func CreateGbkFile(path, content string) error {

	rsp, err := UTF8ToGBK(content)
	if err != nil {
		return errors.New("转换为GBK编码时出错:" + err.Error())
	}

	if err = gfile.PutContents(path, string(rsp)); err != nil {
		return fmt.Errorf("写入文件时出错,路径:%s:%s", path, err.Error())
	}
	return nil

}
