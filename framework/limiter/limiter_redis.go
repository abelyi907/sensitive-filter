package limiter

import (
	"Server/common"
	"Server/framework/log"
	"Server/framework/redis"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"time"
)

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	Requests int           // 窗口期内允许的最大请求数
	Window   time.Duration // 时间窗口长度
}

// SlidingWindowLimiter 滑动窗口限流器
type SlidingWindowLimiter struct {
	client    redis.Redis
	config    RateLimitConfig
	keyPrefix string
	Ctx       *gin.Context
}

// 创建新的滑动窗口限流器
func NewFlagForRedis(ctx *gin.Context, client redis.Redis, config RateLimitConfig) SlidingWindowLimiter {
	return SlidingWindowLimiter{
		client:    client,
		config:    config,
		keyPrefix: common.RedisLimiterPrefix,
		Ctx:       ctx,
	}
}

// Allow 检查是否允许请求
func (rl SlidingWindowLimiter) Allow(ip string) error {

	// 获取当前时间戳（毫秒）
	now := time.Now().UnixNano()
	// Redis键名
	key := fmt.Sprintf(rl.keyPrefix, ip)

	// Lua脚本实现滑动窗口算法
	luaScript := `
local key = KEYS[1]
local max_requests = tonumber(ARGV[1])

-- 获取当前时间戳（纳秒）
local now = tonumber(ARGV[2])


local count = tonumber(redis.call("ZCARD", key))
if count == 0 then
	 redis.call("ZADD", key, now, now)
	 -- 设置键的过期时间（窗口长度+1秒）
	 redis.call("EXPIRE", key, math.ceil(ARGV[3]/1000)+1)
	 return 1
end

if count < max_requests then
    -- 添加当前请求时间戳到有序集合
    redis.call("ZADD", key, now, now)
    return 2
else
    -- 桶满了，就直接呼叫设施返回0
    return 0
end
`

	// 执行Lua脚本
	result, err := rl.client.Eval(
		rl.Ctx,
		luaScript,
		[]string{key},
		rl.config.Requests,              // 最大请求数
		now,                             // 当前时间
		rl.config.Window.Milliseconds(), // 窗口长度（毫秒
	)

	if err != nil {
		return log.Error(rl.Ctx, err, "分布式限流错误")
	}

	res, ok := result.(int64)
	if !ok {
		return log.Error(rl.Ctx, err, "分布式限流语法限流")
	}
	if res != 0 {
		return nil
	}
	return errors.New("limited")
}
