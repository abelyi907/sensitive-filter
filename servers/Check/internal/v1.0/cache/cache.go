package cache

import (
	"Server/framework/oss"

	"time"

	"Server/servers/OpenPlatform/internal/v1.0/config"
	gocache "github.com/abelyi907/go-cache"
)

const OssKeyName = "oss_config"
const OssExpireTime = time.Hour

var Entity = new(gocache.Cache)

func GetOssConfig() oss.Config {
	return config.Config.Oss
}
