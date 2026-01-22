package utils

import (
	"Server/framework/cli"
	"errors"
	"time"
)

var lockNamePrefix = "sys_lock:"
var lockLiveTime = 30 * time.Second // 锁的存活时间,如果没有释放，到期为自动释放

// 加锁,如果锁存在则等待,如果锁不存在则创建
func AddLock(name string) error {
	// 判断锁是否存在，,存在返回错误, 不存在则创建
	name = lockNamePrefix + name
	rsp, err := cli.Redis.Get(name)
	if err != nil {
		return err
	}

	if rsp == "1" {
		return errors.New("锁已存在")
	}
	_, err = cli.Redis.Set(name, "1", lockLiveTime)
	if err != nil {
		return err
	}
	return nil
}

// 释放一个锁
func UnLock(name string) error {
	name = lockNamePrefix + name
	rsp, err := cli.Redis.Del(name)
	if err != nil {
		return err
	}

	if rsp != 1 {
		return errors.New("释放锁失败")
	}

	return nil
}
