/**
 * @Author: yinxi
 * @Date: 2023/9/6 12:11
 * @Description:
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package rbac

import (
	"Server/framework/log"
	"Server/framework/rest/request"
	permify "github.com/Permify/permify-gorm"
	"github.com/Permify/permify-gorm/collections"
	"gorm.io/gorm"
)

type RBAC struct {
	Client *permify.Permify
}

func (rbac *RBAC) Setup(db *gorm.DB) {
	ctx := request.CreateCtx()
	p, err := permify.New(permify.Options{
		Migrate: true,
		DB:      db,
	})
	if err != nil {
		log.Warn(ctx, "创建 RBAC 客户端失败！")
	} else {
		log.Info(ctx, "创建 RBAC 客户端成功！")
	}

	rbac.Client = p
}

func (rbac *RBAC) HasPermission(permission string, permissions collections.Permission) bool {
	for _, value := range permissions {
		if value.Description == permission {
			return true
		}
	}
	return false
}
