package cli

import (
	"Server/framework/db"
	"Server/framework/jwt"
	"Server/framework/log"
	"Server/framework/rbac"
	"Server/framework/redis"
	"sync"
	"time"

	gocache "github.com/abelyi907/go-cache"
	"github.com/gin-gonic/gin"
)

var (
	Db    db.DB
	Db5pk db.DB5pk
	Redis redis.Redis
	Token jwt.Token
	Cache gocache.Cache
	Rbac  rbac.RBAC
	Wg    sync.WaitGroup
)

func Setup(dbCfg db.Config, rdsCfg redis.Config, jwtCfg jwt.Config) {
	Db.Setup(dbCfg)
	Redis.Setup(rdsCfg)
	Token.Setup(jwtCfg, &Redis)
	Rbac.Setup(Db.Client)
}

func Setup5pk(dbCfg db.Config) {
	Db5pk.Setup(dbCfg)
}

// 利用redis加锁，防止并发执行同一个操作,有锁时不能再加锁，否则返回错误
func Lock(ctx *gin.Context, key string, duration time.Duration) error {
	// 检查是否锁定中，如果是，则直接返回
	rsp, err := Redis.Get(key)
	if err != nil {
		return log.Error(ctx, nil, "检查锁失败")
	}
	if rsp == "1" {
		return log.Error(ctx, err, "正在处理中,请稍后再试")
	}

	// 锁定，防止并发操作
	_, err = Redis.Set(key, "1", duration)
	if err != nil {
		return log.Error(ctx, err, "锁订单失败")
	}

	return nil
}

// 利用redis解锁，
func UnLock(ctx *gin.Context, key string) error {
	rsp, err := Redis.Del(key)
	if err != nil {
		return log.Error(ctx, err, "解锁失败.")
	}
	if rsp == 1 {
		return nil
	}

	return log.Error(ctx, nil, "解锁失败!")
}
