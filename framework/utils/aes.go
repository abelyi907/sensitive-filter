package utils

import (
	"Server/common"
	"Server/framework/cli"
	"Server/framework/log"
	"Server/framework/rest/request"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/crypto/gaes"
	"github.com/gogf/gf/v2/encoding/gbase64"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
)

// 解密
func ConfigDecrypt(cryted string) string {
	if len(cryted) == 0 {
		return ""
	}
	key := "FB4221A14B4B4D29B420FDD203C76D02"
	return AesDecrypt(cryted, key)
}

// 加密
func AesConfigEncrypt(cryted, key string) string {
	if len(cryted) == 0 {
		return ""
	}
	return AesEncrypt(cryted, key)
}

// Aes加密cbc , key , iv
func AesEncryptCBC(orig string, key string, iv string) (string, error) {
	enStr, err := gaes.EncryptCBC([]byte(orig), []byte(key), []byte(iv))
	if err != nil {
		return "", errors.New("加密返回失败")
	}
	return gbase64.EncodeToString(enStr), err
}

// Aes解密cbc , key , iv
func AesDecryptCBC(origin string, key string, iv string) (string, error) {
	origin, err := gbase64.DecodeToString(origin)
	if err != nil {
		return "", errors.New("base64解密失败")
	}
	content, err := gaes.DecryptCBC([]byte(origin), []byte(key), []byte(iv))
	if err != nil {
		return "", errors.New("解密失败")
	}
	return string(content), err
}

func AesEncryptCBCStr(orig string) string {
	rsp, _ := AesEncryptCBC(orig, common.AesKey, common.AesIv)
	return rsp
}

// Aes加密
func AesEncrypt(orig string, key string) string {
	// 转成字节数组
	origData := []byte(orig)
	k := []byte(key)

	// 分组秘钥
	block, err := aes.NewCipher(k)
	if err != nil {
		panic(fmt.Sprintf("key 长度必须 16/24/32长度: %s", err.Error()))
	}
	// 获取秘钥块的长度
	blockSize := block.BlockSize()
	// 补全码
	origData = PKCS7Padding(origData, blockSize)
	// 加密模式
	blockMode := cipher.NewCBCEncrypter(block, k[:blockSize])
	// 创建数组
	cryted := make([]byte, len(origData))
	// 加密
	blockMode.CryptBlocks(cryted, origData)
	// 使用RawURLEncoding 不要使用StdEncoding
	// 不要使用StdEncoding  放在url参数中回导致错误
	return base64.RawURLEncoding.EncodeToString(cryted)

}

// Aes解密
func AesDecrypt(cryted string, key string) string {
	// 使用RawURLEncoding 不要使用StdEncoding
	// 不要使用StdEncoding  放在url参数中回导致错误
	crytedByte, _ := base64.RawURLEncoding.DecodeString(cryted)
	k := []byte(key)

	// 分组秘钥
	block, err := aes.NewCipher(k)
	if err != nil {
		panic(fmt.Sprintf("key 长度必须 16/24/32长度: %s", err.Error()))
	}
	// 获取秘钥块的长度
	blockSize := block.BlockSize()
	// 加密模式
	blockMode := cipher.NewCBCDecrypter(block, k[:blockSize])
	// 创建数组
	orig := make([]byte, len(crytedByte))
	// 解密
	blockMode.CryptBlocks(orig, crytedByte)
	// 去补全码
	orig = PKCS7UnPadding(orig)
	return string(orig)
}

// 补码
func PKCS7Padding(ciphertext []byte, blocksize int) []byte {
	padding := blocksize - len(ciphertext)%blocksize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

// 去码
func PKCS7UnPadding(origData []byte) []byte {
	length := len(origData)
	unp := int(origData[length-1])
	return origData[:(length - unp)]
}

// 检查签名是否通过
func CheckSign(obj interface{}, key, sign string) bool {
	if strings.ToLower(sign) == strings.ToLower(GetSign(obj, key)) {
		return true
	}
	return false
}

// GetSign 签名
func GetSign(obj interface{}, key string) string {
	ctx := request.CreateCtx()
	jsonData, err := json.Marshal(obj)
	if err != nil {
		log.Debug(ctx, "[GetSign]: Marshal Error %v", obj)
	}
	var dataParams = make(map[string]interface{})
	err = json.Unmarshal(jsonData, &dataParams)
	if err != nil {
		log.Debug(ctx, "[GetSign]: Unmarshal Error %v", obj)
	}

	var keys []string
	for k := range dataParams {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var joinString string

	for _, k := range keys {
		if strings.EqualFold(k, "sign") {
			continue
		}
		joinString = joinString + k + "=" + fmt.Sprintf("%s", gconv.String(dataParams[k])) + "&"
	}

	joinString = joinString[0:len(joinString)-1] + "#" + key

	md5Sign := MD5Bytes([]byte(joinString))

	return md5Sign
}

// 生成7位随机数
func accessId7() string {
	ctx := request.CreateCtx()
	s1 := gtime.Now().TimestampMilliStr() // 170953 325503 0
	rsp := gconv.Int(s1[1:7]) + gconv.Int(s1[7:])
	result := gconv.String(rsp + 1000000)
	// 向redis查询是否重复，如果没有重复则返回，如果重复则重新生成
	script := gfile.GetContents("./script/QuerySaveAccessId.lua")
	redisRsp, err := cli.Redis.Eval(ctx,
		script,
		[]string{gconv.String(common.RedisAccessIdSet)},
		result,
	)
	if err != nil {
		log.Warnf(ctx, "查询redis中AccessId是否重复失败:%s", err.Error())
	}
	if redisRsp == -1 {
		return accessId7()
	}
	return result
}

// 生成游戏accessId
func GenerateGameAccessId() string {
	return "g" + accessId7()
}

// 生成游戏editionId
func GenerateEditionAccessId() string {
	return "e" + accessId7()
}

// 生成用户editionId
func GenerateUserAccessId() string {
	return "u" + accessId7()
}

// 随机字符串,可以指定长度，不保证唯一性
func RandStr(length int) string {
	const charset = "abcdefghijklmnpqrstuvwxyzABCDEFGHIJKLMNPQRSTUVWXYZ123456789"
	randomBytes := make([]byte, length)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return ""
	}
	for i := 0; i < length; i++ {
		randomBytes[i] = charset[randomBytes[i]%byte(len(charset))]
	}
	return string(randomBytes)
}

// 随机字符串,可以指定长度，不保证唯一性(只有字母)
func RandStrLetter(length int) string {
	const charset = "abcdefghijklmnpqrstuvwxyzABCDEFGHIJKLMNPQRSTUVWXYZ"
	randomBytes := make([]byte, length)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return ""
	}
	for i := 0; i < length; i++ {
		randomBytes[i] = charset[randomBytes[i]%byte(len(charset))]
	}
	return string(randomBytes)
}

// 生成随机6位数数字
func RandInt6() string {
	code := grand.N(100000, 999999)

	return gconv.String(code)
}
