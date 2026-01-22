/**
 * @Author: yinxi
 * @Date: 2023/8/30 21:57
 * @Description: 分页
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package db

import (
	"gorm.io/gorm"
	"math"
)

const DefaultPageSize = 20

// 分页请求参数结构
type ReqPage struct {
	PageIndex int `json:"page" form:"page"`
	PageSize  int `json:"page_size" form:"page_size"`
}

// 分页响应结果结构
type ResPage struct {
	Count     int64          `json:"count"`
	PageIndex int            `json:"page"`
	PageSize  int            `json:"page_size"`
	PageCount int            `json:"page_count"`
	Other     map[string]any `json:"other"`
	List      any            `json:"list"`
}

/**
 * Page
 *  @Description: 执行分页
 *  @param db 数据库连接实例
 *  @param req 分页请求参数
 *  @param list 用来保存记录结果的列表
 *  @return *ResPage 返回分页结果，其中包含了记录数量、分页页码信息、记录列表等信息
 *  @return error 返回错误
 */
func Page(db *gorm.DB, req *ReqPage, list any) (*ResPage, error) {
	// 入参检查
	if req.PageIndex <= 0 {
		req.PageIndex = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = DefaultPageSize
	}

	// 返回结果
	var result ResPage
	result.PageIndex = req.PageIndex
	result.PageSize = req.PageSize

	// 计数
	if err := db.Count(&result.Count).Error; err != nil {
		return nil, err
	}
	result.PageCount = int(math.Ceil(float64(result.Count) / float64(result.PageSize)))

	// 分页
	offset := (req.PageIndex - 1) * req.PageSize
	limit := req.PageSize
	db = db.Limit(limit).Offset(offset).Find(list)
	result.List = list

	return &result, db.Error
}

/**
 * CustomPage
 *  @Description: 自定义分页，用于包装调用者分页后的数据
 *  @param totalCount 记录总数
 *  @param req 分页请求参数
 *  @param list 用来保存记录结果的列表
 *  @return *ResPage 返回分页结果，其中包含了记录数量、分页页码信息、记录列表等信息
 *  @return error 返回错误
 */
func CustomPage(totalCount int64, req *ReqPage, list any) (*ResPage, error) {
	var result ResPage
	result.Count = totalCount
	result.PageIndex = req.PageIndex
	result.PageSize = req.PageSize
	result.PageCount = int(math.Ceil(float64(result.Count) / float64(result.PageSize)))
	result.List = list

	return &result, nil
}
