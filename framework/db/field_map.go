package db

import (
	"database/sql/driver"

	"github.com/gogf/gf/v2/util/gconv"
)

// 定义自定义类型：封装 map[string]any
type MapStringAny map[string]interface{}

// 实现 driver.Valuer 接口：将 map 序列化为 JSON 字符串（存入 varchar）
func (m MapStringAny) Value() (driver.Value, error) {
	// 空 map 处理：避免存入 "null"，可根据需求调整
	if len(m) == 0 {
		return "", nil
	}
	// 序列化为 JSON 字符串
	return gconv.String(m), nil
}

// 实现 sql.Scanner 接口：将 varchar 中的 JSON 字符串解析回 map
func (m *MapStringAny) Scan(value interface{}) error {
	if value == nil {
		*m = make(MapStringAny) // 空值初始化为空 map
		return nil
	}
	*m = MapStringAny(gconv.Map(value))
	return nil
}
