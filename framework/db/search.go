/**
 * @Author: yinxi
 * @Date: 2023/8/31 14:47
 * @Description: 模糊搜索
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package db

import (
	"fmt"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"gorm.io/gorm"
	"reflect"
	"strings"
)

// 模糊搜索请求参数结构
type ReqSearch struct {
	SearchKey         string   `json:"search_key" form:"search_key"`
	CreatedAtStart    string   `json:"created_at_start" form:"created_at_start"`
	CreatedAtEnd      string   `json:"created_at_end" form:"created_at_end"`
	SearchBetweenAnd  []string `json:"search_between_and" form:"search_between_and"`   // 数值比较,格式: search_between_and=字段名1,最小值1,最大值1&search_between_and=字段名2,最小值2,最大值2
	SearchBetweenOr   []string `json:"search_between_or" form:"search_between_or"`     // 数值比较,格式: search_between_or=字段名1,最小值1,最大值1&search_between_or=字段名2,最小值2,最大值2
	SearchContainsOr  []string `json:"search_contains_or" form:"search_contains_or"`   // 数值包含,格式: search_contains_or=字段名1,值1&search_contains_or=字段名2,值2
	SearchContainsAnd []string `json:"search_contains_and" form:"search_contains_and"` // 数值包含,格式: search_contains_and=字段名1,值1&search_contains_and=字段名2,值2
	SearchEqualOr     []string `json:"search_equal_or" form:"search_equal_or"`         // 数值等于,格式: search_equal_or=字段名1,值1&search_equal_or=字段名2,值2
	SearchEqualAnd    []string `json:"search_equal_and" form:"search_equal_and"`       // 数值等于,格式: search_equal_and=字段名1,值1&search_equal_and=字段名2,值2
	SearchOrder       []string `json:"search_order" form:"search_order"`               // 排序,格式: search_order=字段名1,值1&search_order=字段名2,值2
}

type ReqFilter struct {
	Status *uint `json:"status" form:"status"`
}

// 执行模糊搜索
func Search(db *gorm.DB, req *ReqSearch, m ISearchModel) *gorm.DB {
	if len(req.SearchKey) > 0 {
		searchVal := fmt.Sprintf("%%%v%%", req.SearchKey)
		set := m.SearchSet()
		tx := GDB.Client
		for i := 0; i < len(set); i++ {
			searchKey := set[i]
			tx = tx.Or(fmt.Sprintf("[%s] like ?", searchKey), searchVal)
		}
		db.Where(tx)
	}

	db = formatCompare(db, req)

	if req.CreatedAtStart != "" {
		db = db.Where("created_at >=?", req.CreatedAtStart)
	}

	if req.CreatedAtEnd != "" {
		db = db.Where("created_at <=?", req.CreatedAtEnd)
	}

	return db
}

// 构建可搜索字段，由于使用了反射，需要模型在 init 函数中调用本方法，以便提高性能
func BuildSearchSet(typ any) []string {
	res := make([]string, 0)
	t := reflect.TypeOf(typ)
	n := t.NumField()
	for i := 0; i < n; i++ {
		field := t.Field(i)
		tag := field.Tag
		tagJson := tag.Get("json")
		tagSearch := tag.Get("search")
		if len(tagJson) > 0 && len(tagSearch) > 0 {
			arr := strings.Split(tagJson, ",")
			if len(arr) > 0 {
				res = append(res, arr[0])
			}
		}
	}
	return res
}

// //构建比较查询条件
func formatCompare(db *gorm.DB, req *ReqSearch) *gorm.DB {
	if len(req.SearchBetweenAnd) != 0 {
		for _, v := range req.SearchBetweenAnd {
			arr := strings.Split(v, ",")
			if len(arr) != 3 {
				continue
			}
			fieldName := arr[0]

			if arr[1] != "" {
				if gstr.IsNumeric(arr[1]) {
					db = db.Where(fmt.Sprintf("%s >= ?", fieldName), gconv.Float64(arr[1]))
				} else {
					db = db.Where(fmt.Sprintf("%s >= ?", fieldName), arr[1])
				}
			}
			if arr[2] != "" {
				if gstr.IsNumeric(arr[1]) {
					db = db.Where(fmt.Sprintf("%s <= ?", fieldName), gconv.Float64(arr[2]))
				} else {
					db = db.Where(fmt.Sprintf("%s <= ?", fieldName), arr[2])
				}
			}
		}
	}

	if len(req.SearchBetweenOr) != 0 {
		tx := GDB.Client
		for _, v := range req.SearchBetweenOr {
			tx2 := GDB.Client
			arr := strings.Split(v, ",")
			if len(arr) != 3 {
				continue
			}
			fieldName := arr[0]
			minValue := gconv.Float64(arr[1])
			maxValue := gconv.Float64(arr[2])
			if arr[1] != "" {
				tx2 = tx2.Where(fmt.Sprintf("%s >= ?", fieldName), minValue)
			}
			if arr[2] != "" {
				tx2 = tx2.Where(fmt.Sprintf("%s <= ?", fieldName), maxValue)
			}
			tx = tx.Or(tx2)
		}
		db = db.Where(tx)
	}

	if len(req.SearchContainsOr) != 0 {
		tx := GDB.Client
		for _, v := range req.SearchContainsOr {
			tx2 := GDB.Client
			arr := strings.Split(v, ",")
			if len(arr) != 2 {
				continue
			}
			fieldName := arr[0]
			tx2 = tx2.Where(fmt.Sprintf("%s  like ?", fieldName), "%"+arr[1]+"%")
			tx = tx.Or(tx2)
		}
		db = db.Where(tx)
	}

	if len(req.SearchContainsAnd) != 0 {
		for _, v := range req.SearchContainsAnd {
			arr := strings.Split(v, ",")
			if len(arr) != 2 {
				continue
			}
			fieldName := arr[0]
			db = db.Where(fmt.Sprintf("%s  like ?", fieldName), "%"+arr[1]+"%")
		}
	}

	if len(req.SearchEqualOr) != 0 {
		tx := GDB.Client
		for _, v := range req.SearchEqualOr {
			tx2 := GDB.Client
			arr := strings.Split(v, ",")
			if len(arr) != 2 {
				continue
			}
			tx2 = tx2.Where(arr[0], arr[1])
			tx = tx.Or(tx2)
		}
		db = db.Where(tx)
	}

	if len(req.SearchEqualAnd) != 0 {
		tx := GDB.Client
		for _, v := range req.SearchEqualAnd {
			tx2 := GDB.Client
			arr := strings.Split(v, ",")
			if len(arr) != 2 {
				continue
			}
			tx2 = tx2.Where(arr[0], arr[1])
			tx = tx.Or(tx2)
		}
		db = db.Where(tx)
	}

	return db
}
