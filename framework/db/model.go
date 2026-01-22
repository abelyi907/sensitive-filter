/**
 * @Author: Abel
 * @Date: 2025/03/31 19:29
 * @Description:
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package db

import (
	"database/sql/driver"
	"fmt"
	"github.com/gogf/gf/v2/os/gtime"
	"gorm.io/plugin/soft_delete"
	"time"
)

// 数据表共有字段：创建时间、更新时间、软删时间
type CUD struct {
	CreatedAt LocalTime             `gorm:"column:created_at;type:datetime;comment:创建时间;autoCreateTime" json:"created_at"`
	UpdatedAt LocalTime             `gorm:"column:updated_at;type:datetime;comment:更新时间;autoUpdateTime" json:"updated_at"`
	DeletedAt soft_delete.DeletedAt `gorm:"DeletedAtField:deleted_at" json:"deleted_at"`
}

// 可搜索模型接口，其实例需要实现 SearchSet 接口，以便框架能读取到可搜索的字段
type ISearchModel interface {
	SearchSet() []string
}

// 解决查询返回的时间字段中有时区的字符串
type LocalTime time.Time

func (t *LocalTime) MarshalJSON() ([]byte, error) {
	tTime := time.Time(*t)
	if tTime.IsZero() {
		return []byte(`""`), nil // 返回空字符串的 JSON 表示
	}
	return []byte(fmt.Sprintf("\"%v\"", tTime.Format("2006-01-02 15:04:05"))), nil
}

func (t LocalTime) Value() (driver.Value, error) {
	var zeroTime time.Time
	tlt := time.Time(t)
	// 判断给定时间是否和默认零时间的时间戳相同
	if tlt.UnixNano() == zeroTime.UnixNano() {
		return nil, nil
	}
	return tlt, nil
}

func (t *LocalTime) Scan(v interface{}) error {
	if value, ok := v.(time.Time); ok {
		*t = LocalTime(value)
		return nil
	}
	return fmt.Errorf("can not convert %v to timestamp", v)
}

func (t LocalTime) Timestamp() int64 {
	return gtime.New(t.String()).Timestamp()
}

// 格式化时间
func (t *LocalTime) Format(param string) string {
	tt := time.Time(*t)
	if tt.IsZero() {
		return ""
	}
	return gtime.New(tt).Format(param)
}

func (t LocalTime) String() string {
	tt := time.Time(t)
	if tt.IsZero() {
		return ""
	}
	return gtime.New(tt).Format("Y-m-d H:i:s")
}
