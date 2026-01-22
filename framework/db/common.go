/**
 * @Author: yinxi
 * @Date: 2023/8/31 20:46
 * @Description: 工具类公共方法
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package db

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

/**
 * Exists
 *  @Description: 根据指定字段判断记录是否存在
 *  @param tx
 *  @param m
 *  @param key
 *  @param val
 *  @return bool
 */
func Exists(tx *gorm.DB, m ISearchModel, key string, val any) bool {
	if err := tx.Take(m, fmt.Sprintf("%v = ?", key), val).Error; err != nil {
		return false
	}
	return true
}

/**
 * First
 *  @Description: 根据指定字段获取一条记录
 *  @param tx
 *  @param m
 *  @param key
 *  @param val
 *  @return bool
 *  @return error
 */
func First(tx *gorm.DB, m ISearchModel, key string, val any) (bool, error) {
	if err := tx.First(m, fmt.Sprintf("%v = ?", key), val).Error; err != nil {
		return false, err
	}
	return true, nil
}

/**
 * First
 *  @Description: 根据多个字段获取一条记录
 *  @param tx
 *  @param m
 *  @param key
 *  @param val
 *  @return bool
 *  @return error
 */
func Firsts(tx *gorm.DB, m ISearchModel, conditions map[string]interface{}) (bool, error) {
	// 遍历条件 map，为每个字段添加条件
	for key, val := range conditions {
		tx = tx.Where(fmt.Sprintf("%v = ?", key), val)
	}
	if err := tx.First(m).Error; err != nil {
		return false, err
	}
	return true, nil
}

/**
 * Save
 *  @Description: 保存记录
 *  @param tx
 *  @param m
 *  @return error
 */
func Save(tx *gorm.DB, m ISearchModel) error {
	return tx.Save(m).Error
}

/**
 * MakeProcSql
 *  @Description: 构造存储过程
 *  @param tx
 *  @param m
 *  @return error
 */
func MakeProcSql(ctx *gin.Context, condition interface{}, procName string) string {
	// TODO:验证 拼接效率
	tt := reflect.TypeOf(condition)
	vv := reflect.ValueOf(condition)
	query := ""  // 查询条件|传入参数
	out := ""    // 额外返回参数
	result := "" // 搜索字段|返回字段
	if tt != nil {
		for i := 0; i < tt.NumField(); i++ {
			// 获取每个成员的结构体字段类型
			fieldType := tt.Field(i)
			name := fieldType.Tag.Get("json")
			typ := fieldType.Tag.Get("type")
			adParam := fieldType.Tag.Get("ad_param")
			if typ == "" || adParam == "" { // 验证字段类型和参数类型
				continue
			}
			if strings.Contains(typ, "char") || strings.Contains(typ, "date") {
				query = fmt.Sprintf("%v declare @%v %v; set @%v='%v';", query, name, typ, name, vv.Field(i))
			} else {
				query = fmt.Sprintf("%v declare @%v %v; set @%v=%v;", query, name, typ, name, vv.Field(i))
			}
			if adParam == "output" || adParam == "InputOutput" {
				result = fmt.Sprintf("%v @%v OUTPUT,", result, name)
				out = fmt.Sprintf("%v @%v,", out, name)
			} else {
				result = fmt.Sprintf("%v @%v,", result, name)
			}
		}
	}

	if len(out) > 1 {
		out = strings.Trim(out, ",")
		result = strings.Trim(result, ",")
		result = fmt.Sprintf("%v exec %v %v; select %v as  record_count", query, procName, result, out)
	} else {
		result = strings.Trim(result, ",")
		result = fmt.Sprintf("%v exec %v %v", query, procName, result)
	}
	return result
}

// MyUniqueIdentifier 为了实现MarshalText接口,实现string的自动转化
type MyUniqueIdentifier string

// MarshalText json反序列化过程中,会优先考虑对象是否实现了MarshalText() (text []byte, err error)接口
// 实现此接口将mssql.UniqueIdentifier到string自动化,无需特殊处理
func (mu MyUniqueIdentifier) MarshalText() (text []byte, err error) {
	return guidConvert(mu), nil
}

func guidConvert(guid MyUniqueIdentifier) []byte {
	if len(guid) == 0 {
		return []byte{}
	}
	reverse := func(b []byte) {
		for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
			b[i], b[j] = b[j], b[i]
		}
	}
	raw := make([]byte, len(guid))
	copy(raw, guid[:])

	reverse(raw[0:4])
	reverse(raw[4:6])
	reverse(raw[6:8])

	UniqueIdentifierStr := fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:])
	return []byte(strings.ToUpper(UniqueIdentifierStr))
}
