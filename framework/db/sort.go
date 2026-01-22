/**
 * @Author: yinxi
 * @Date: 2023/8/31 18:04
 * @Description: 排序
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package db

import (
	"fmt"
	"gorm.io/gorm"
)

// 模糊搜索请求参数结构，排序字段和排序方式需要一一对应，若不对应默认使用desc排序
type ReqSort struct {
	SortKey []string `json:"sort_key" form:"sort_key"`
	SortVal []string `json:"sort_val" form:"sort_val"`
}

// 执行排序
func Sort(db *gorm.DB, req *ReqSort) *gorm.DB {
	// 全局默认排序
	if len(req.SortKey) == 0 {
		req.SortKey = []string{"id"}
		req.SortVal = []string{"desc"}
	}

	keyLen := len(req.SortKey)
	valLen := len(req.SortVal)
	for i := 0; i < keyLen; i++ {
		key := req.SortKey[i]
		val := "desc"
		if i < valLen {
			val = req.SortVal[i]
			// 若没有显式指定升序，则默认使用降序
			if val != "asc" {
				val = "desc"
			}
		}
		if key != "" {
			db = db.Order(fmt.Sprintf("%s %s", key, val))
		}
	}

	return db
}
