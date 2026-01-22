package cache

import (
	"Server/framework/redis"
	"encoding/json"
	"errors"
	"time"
)

type Cache struct {
	redis *redis.Redis
}

func (c *Cache) Setup(rds *redis.Redis) {
	c.redis = rds
}

/**
 * Load
 *  @Description:	读取缓存
 *  @param key		键名
 *  @param data		返回数据
 */
func (c *Cache) Load(key string, data any) error {
	val, err := c.redis.Get(key)
	if err != nil {
		return err
	}

	if val == "" {
		return errors.New("Not found")
	}
	err = json.Unmarshal([]byte(val), data)
	return err
}

/**
 * Save
 *  @Description:	保存缓存
 *  @param key		键名
 *  @param data		要保存的数据
 *  @param exp		过期时间（秒）
 */
func (c *Cache) Save(key string, data any, exp time.Duration) error {
	val, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if _, err = c.redis.Set(key, val, exp); err != nil {
		return err
	}

	return nil
}

func (c *Cache) Delete(key string) error {
	if _, err := c.redis.Del(key); err != nil {
		return err
	}

	return nil
}
