/**
 * @Author: yinxi
 * @Date: 2023/8/29 11:35
 * @Description: MD5工具
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package utils

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
	"math/rand"
	url2 "net/url"
	"sort"
	"strings"
	"time"
)

func MD5String(str string) string {
	rsp, _ := gmd5.EncryptString(str)
	return rsp
}

func MD5Bytes(bytes []byte) string {
	m := md5.New()
	m.Write(bytes)
	return hex.EncodeToString(m.Sum(nil))
}

func Sign(obj map[string]any, key string) (string, error) {

	var keys []string
	for k := range obj {
		keys = append(keys, k)
	}
	// ASCII排序签名
	sort.Strings(keys)
	var joinString string

	for _, k := range keys {
		if strings.EqualFold(k, "Sign") {
			continue
		}
		joinString += k + "=" + gconv.String(obj[k]) + "&"
	}
	joinString = joinString[0:len(joinString)-1] + "#" + key
	md5Sign := MD5String(joinString)

	return md5Sign, nil
}

// 向游戏Gc发送请求时的签名
func SignGc(obj map[string]any, key string) (string, error) {

	var keys []string
	for k := range obj {
		keys = append(keys, k)
	}
	// ASCII排序签名
	sort.Strings(keys)
	var joinString string

	for _, k := range keys {
		if strings.EqualFold(k, "Sign") {
			continue
		}
		joinString += k + "=" + gconv.String(obj[k]) + "&"
	}
	joinString = joinString + "key=" + key
	md5Sign := MD5String(joinString)

	return md5Sign, nil
}

// 签名对比, key为签名密钥
func SignCompare(obj map[string]any, key string) (bool, error) {
	SignStr, err := Sign(obj, key)
	if err != nil {
		return false, err
	}
	requestSign := gconv.String(obj["sign"])
	if !strings.EqualFold(SignStr, requestSign) || gconv.String(obj["timestamp"]) == "" {
		return false, errors.New("签名错误")
	}
	return true, nil
}

// 创建一个uuid值
func CreateUUid() string {
	uuid := guid.S()
	uuid = uuid[0:8] + "-" + uuid[8:12] + "-" + uuid[12:16] + "-" + uuid[16:20] + "-" + uuid[20:]
	return strings.ToUpper(uuid)
}

func GetRandomString(length int) string {
	str := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	bytes := []byte(str)
	result := []byte{}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < length; i++ {
		result = append(result, bytes[r.Intn(len(bytes))])
	}
	return string(result)
}

// 获取url的主机值
func GetHostForUrl(url string) string {
	u, err := url2.Parse(url)
	if err != nil {
		return ""
	}
	return u.Host
}
