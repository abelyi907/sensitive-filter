package utils

import (
	"Server/framework/cli"
	"Server/framework/log"
	"github.com/gin-gonic/gin"
	"time"
)

// 获取redis数据字符串形式,判断是否是目标值，若不是再次尝试，总共尝试total次，每次间隔preTime
func TryGetRedisKeyString(ctx *gin.Context, key, toVal string, preTime time.Duration, total int) (string, error) {
	log.Infof(ctx, "尝试获取redis数据失败:%s  =>%s", key, toVal)
	for i := 0; i < total; i++ {
		if rspRedis, errRedis := cli.Redis.Get(key); errRedis != nil {
			time.Sleep(preTime)
			continue
		} else {
			if rspRedis != toVal {
				time.Sleep(preTime)
				continue
			}
			return rspRedis, nil
		}
	}
	return "", nil
}
