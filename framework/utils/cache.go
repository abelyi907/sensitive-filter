package utils

import (
	"Server/framework/cli"
	"Server/framework/log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

// 获取缓存数据，如果缓存没有，侧侧执行do方法，并返回结果
func GetCacheData(ctx *gin.Context, key string, exp time.Duration, do func() (any, error)) (any, error) {
	key = MD5String(key)
	rsp, _ := cli.Cache.Get(key)
	if rsp != "" {
		log.Info(ctx, "获取缓存数据:"+key)
		LastData := gconv.Map(rsp)
		rspTemp := gconv.Map(LastData["data"])
		// 计算时间差
		cacheTime := gtime.NewFromTimeStamp(gconv.Int64(LastData["time"]))
		rspTemp["__cache_seconds"] = gconv.Int(gtime.Now().Sub(cacheTime).Seconds())
		return rspTemp, nil
	}
	log.Info(ctx, "缓存数据不存在:"+key+", 开始执行业务逻辑取数据")
	timeStr := gtime.Now().Timestamp()
	gotData, err := do()
	if err != nil {
		return nil, err
	}
	LastData := map[string]any{
		"time": timeStr,
		"data": gotData,
	}
	if err = cli.Cache.Set(key, LastData, exp); err != nil {
		return nil, log.Error(ctx, err, "设置缓存失败:"+err.Error())
	}
	//计算缓存时间
	gotDataMap := gconv.Map(gotData)
	gotDataMap["__cache_seconds"] = 0
	return gotDataMap, nil
}
