/**
 * @Author: yinxi
 * @Date: 2023/8/28 13:48
 * @Description: 封装数据库客户端
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package db

import (
	"Server/framework/log"
	"Server/framework/rest/request"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/util/gconv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"net/url"
)

type DB struct {
	Client *gorm.DB
}

type DB5pk struct {
	Client *gorm.DB
}

var GDB DB // 全局数据库客户端,可直接使用

// 传入参数，连接新的数据库连接
func NewClient(ctx *gin.Context, cfg Config) (*gorm.DB, error) {
	defer func() {
		if err := recover(); err != nil {
			_ = log.Error(ctx, nil, "新连数据库连接异常：%v", gconv.String(err))
		}
	}()
	dsn := fmt.Sprintf("sqlserver://%v:%v@%v:%v?database=%v", cfg.User, url.QueryEscape(cfg.Pass), cfg.Host, cfg.Port, cfg.Name)
	client, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{
		Logger: &log.Channel.Sql,
	})
	if err != nil {
		log.Fatal(ctx, "连接数据库 %v@%v:%v 失败！\n", cfg.Name, cfg.Host, cfg.Port)
		return nil, err
	} else {
		log.Info(ctx, "连接数据库 %v@%v:%v 成功！\n", cfg.Name, cfg.Host, cfg.Port)
	}
	return client, nil

}

func (d *DB) Setup(cfg Config) {
	ctx := request.CreateCtx()
	// time.Local = time.FixedZone("UTC-8", -8*60*60)
	dsn := fmt.Sprintf("sqlserver://%v:%v@%v:%v?database=%v", cfg.User, url.QueryEscape(cfg.Pass), cfg.Host, cfg.Port, cfg.Name)
	client, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{
		Logger: &log.Channel.Sql,
	})
	if err != nil {
		log.Fatal(ctx, "连接数据库 %v@%v:%v 失败！\n", cfg.Name, cfg.Host, cfg.Port)
	} else {
		log.Info(ctx, "连接数据库 %v@%v:%v 成功！\n", cfg.Name, cfg.Host, cfg.Port)
	}

	d.Client = client
	GDB.Client = client
	Orm.newClient(client)

}
func (d *DB5pk) Setup(cfg Config) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%v)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true", cfg.User, url.QueryEscape(cfg.Pass), cfg.Host, cfg.Port, cfg.Name)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: &log.Channel.Sql})
	if err != nil {
		fmt.Printf("连接5pk数据库 %v@%v:%v 失败！\n", cfg.Name, cfg.Host, cfg.Port)
		return
	} else {
		fmt.Printf("连接5pk数据库 %v@%v:%v 成功！\n", cfg.Name, cfg.Host, cfg.Port)
	}
	d.Client = db

}
