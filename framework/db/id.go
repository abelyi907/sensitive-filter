/**
 * @Author: yinxi
 * @Date: 2023/9/1 12:51
 * @Description: 通用ID请求结构
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package db

import "gorm.io/gorm"

type ReqId struct {
	Id uint `json:"id" validate:"required" msg:"ID不能为空" form:"id"`
}

func IdExists(tx *gorm.DB, m ISearchModel, id uint) bool {
	return Exists(tx, m, "id", id)
}

// 删除
type ReqIds struct {
	Ids []int `json:"ids"   form:"ids"`
}
