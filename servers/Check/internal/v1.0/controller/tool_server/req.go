/**
 * @Author: Abel
 * @Date: 2023/10/19 10:17
 * @Description:
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package tool_server

import "Server/framework/db"

type reqCreate struct {
	Title     string `json:"title" binding:"required" form:"title"`
	Ip        string `json:"ip"   form:"ip"`
	Status    bool   `json:"status" form:"status"`
	PluginIds []int  `json:"plugin_ids"` // 关联的插件列表

}

type reqUpdate struct {
	db.ReqId
	reqCreate
}

type reqList struct {
	List db.ReqList
}

type reqTest struct {
	List db.ReqList
}

type reqDelete struct {
	Ids []int `json:"ids"   form:"ids"`
}
