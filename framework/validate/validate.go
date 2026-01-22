package validate

import (
	"github.com/go-playground/validator/v10"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/util/gconv"
)

// 添加新的验证器流程
// 1. Init()函数里初始化验证器函数

var Entity *validator.Validate
var validateMap = map[string]func(field validator.FieldLevel) bool{} // 注册的验证器函数
func Init() {
	validateMap["regex"] = Regex
	validateMap["not_before_now"] = NotBeforeNow
}

// 注册
func RegisterValidation() {
	// 注册自定义验证函数
	Entity = validator.New(validator.WithRequiredStructEnabled())
	Init()
	for k, v := range validateMap {
		_ = Entity.RegisterValidation(k, v)
	}
}

func Regex(field validator.FieldLevel) bool {
	// 定义支持的正则,结构体tag中使用regex=xxx
	value := field.Field()
	thisV := gconv.String(value.Interface())
	return gregex.IsMatchString(field.Param(), thisV)

}

// 不能小于现在时间,支持往后延迟一定的时间间隔,参数是秒
func NotBeforeNow(fl validator.FieldLevel) bool {
	startTime := gtime.NewFromStr(fl.Field().String())
	now := gtime.Now().Timestamp()
	param := fl.Param()
	if startTime.Timestamp() >= now-gconv.Int64(param) {
		return true
	}
	return false
}
