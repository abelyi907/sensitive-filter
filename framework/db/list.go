/**
 * @Author: yinxi
 * @Date: 2023/8/31 18:49
 * @Description: 查询列表，集成模糊查询、排序、分页
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package db

import (
	"gorm.io/gorm"
)

// 列表请求结构
type ReqList struct {
	ReqSearch
	ReqSort
	ReqPage
}

// 返回其它自定义的列表结构
type RspOtherList struct {
	List any `json:"list"`
}

// 执行分页列表查询
// list: 列表指针,传入参数为&[]any， 否则gorm的hook可能会执行不成功
func ListPage(db *gorm.DB, req *ReqList, m ISearchModel, list any) (*ResPage, error) {
	db = db.Model(m)
	db = Search(db, &req.ReqSearch, m)
	db = Sort(db, &req.ReqSort)
	return Page(db, &req.ReqPage, list)
}
