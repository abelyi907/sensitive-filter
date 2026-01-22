/**
 * @Author: yinxi
 * @Date: 2023/8/28 13:48
 * @Description: 封装 Redis 客户端
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package redis

import (
	"Server/framework/log"
	"Server/framework/rest/request"
	"Server/framework/text"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
}

func (r *Redis) Setup(cfg Config) {
	ctx := request.CreateCtx()
	rds := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Pass,
		DB:       cfg.Name,
	})

	_, err := rds.Ping(ctx).Result()
	if err != nil {
		log.Warn(ctx, "连接 Redis %v:%v 失败！", cfg.Host, cfg.Port)
	} else {
		log.Info(ctx, "连接 Redis %v:%v 成功！", cfg.Host, cfg.Port)
	}
	r.client = rds
}

func (r *Redis) Get(key string) (string, error) {
	res, err := r.client.Get(context.Background(), key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return res, err
}

func (r *Redis) Set(key string, val any, exp time.Duration) (string, error) {
	return r.client.Set(context.Background(), key, val, exp).Result()
}

func (r *Redis) Keys(key string) ([]string, error) {
	return r.client.Keys(context.Background(), key).Result()
}

func (r *Redis) Incr(key string) (int64, error) {
	return r.client.Incr(context.Background(), key).Result()
}

func (r *Redis) Decr(key string) (int64, error) {
	return r.client.Decr(context.Background(), key).Result()
}

func (r *Redis) Del(key string) (int64, error) {
	return r.client.Del(context.Background(), key).Result()
}

func (r *Redis) HSet(key string, values ...interface{}) (int64, error) {
	return r.client.HSet(context.Background(), key, values...).Result()
}

// 返回: string为字段的内容, bool表示这个字段是否存在
func (r *Redis) HGet(key, field string) (string, bool) {
	rsp, err := r.client.HGet(context.Background(), key, field).Result()
	if err != nil {
		if err.Error() == text.RedisRspNil {
			return "", false
		}
		fmt.Println("redis HGet获取key:" + key + "报错:" + err.Error())
	}
	return rsp, true
}

func (r *Redis) HDel(key, field string) (int64, error) {
	return r.client.HDel(context.Background(), key, field).Result()
}

func (r *Redis) Eval(ctx *gin.Context, script string, keys []string, args ...any) (any, error) {
	// log.Infof(ctx, "在redis中执行lua脚本:%s", script+" keys:"+gconv.String(keys)+" args:"+gconv.String(args))
	return r.client.Eval(ctx, script, keys, args...).Result()
}

func (r *Redis) EvalAndLog(ctx *gin.Context, script string, keys []string, args ...any) (any, error) {
	log.Infof(ctx, "在redis中执行lua脚本:%s", script+" keys:"+gconv.String(keys)+" args:"+gconv.String(args))
	return r.client.Eval(ctx, script, keys, args...).Result()
}

func (r *Redis) ZAdd(key string, members ...redis.Z) (int64, error) {
	return r.client.ZAdd(context.Background(), key, members...).Result()
}

func (r *Redis) ZRangeByScore(key string, rangeBy *redis.ZRangeBy) ([]string, error) {
	return r.client.ZRangeByScore(context.Background(), key, rangeBy).Result()
}

func (r *Redis) ZRem(key string, members ...interface{}) (int64, error) {
	return r.client.ZRem(context.Background(), key, members...).Result()
}

// 向队列头部插入元素
func (r *Redis) LPUSH(key string, values ...interface{}) (int64, error) {
	return r.client.LPush(context.Background(), key, values...).Result()
}

// 移出并获取列表的最后一个元素
func (r *Redis) BRPOP(ctx *gin.Context, key ...string) string {
	rsp, err := r.client.BRPop(ctx, time.Second*1, key...).Result()
	if errors.Is(err, redis.Nil) {
		return ""
	}
	if err != nil {
		_ = log.Error(ctx, nil, "redis BRPop报错:"+err.Error())
		return ""
	}
	if len(rsp) == 2 {
		return rsp[1]
	}
	return ""
}
