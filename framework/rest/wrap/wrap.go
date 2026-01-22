/**
 * @Author: yinxi
 * @Date: 2023/8/30 16:44
 * @Description:
 * 业务处理函数包装器，避免重复代码：
 * 1.利用反射统一处理请求参数结构
 * 2.统一包裹数据库事务
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package wrap

import (
	"Server/common"
	"Server/framework/cli"
	"Server/framework/rest/request"
	"Server/framework/rest/response"
	"Server/framework/utils"
	"Server/framework/validate"
	"errors"
	"fmt"
	"reflect"

	"github.com/getsentry/sentry-go"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type wrapMode uint

const (
	ModeNone wrapMode = iota
	ModeGin
	ModeGorm
	ModeGinGorm
)

func None(handlerFunc any) func(ctx *gin.Context) {
	return wrap(handlerFunc, ModeNone)
}

func Gin(handlerFunc any) func(ctx *gin.Context) {
	return wrap(handlerFunc, ModeGin)
}

func Gorm(handlerFunc any) func(ctx *gin.Context) {
	return wrap(handlerFunc, ModeGorm)
}

func GinGorm(handlerFunc any) func(ctx *gin.Context) {
	return wrap(handlerFunc, ModeGinGorm)
}

// 参数：handlerFunc 真正处理业务的函数
// 返回：包装后的处理函数，提供给gin框架调用
func wrap(handlerFunc any, mode wrapMode) func(*gin.Context) {

	paramNum := reflect.TypeOf(handlerFunc).NumIn()
	funcValue := reflect.ValueOf(handlerFunc)
	funcType := reflect.TypeOf(handlerFunc)

	// 判断是否 Func
	if funcType.Kind() != reflect.Func {
		panic("路由响应的类型必须是函数")
	}

	// 判断参数数目和类型是否合法
	if mode == ModeNone {
		return func(c *gin.Context) {
			c = InitRequest(c)
			var rets []reflect.Value
			if paramNum == 0 {
				rets = funcValue.Call(nil)
			} else if paramNum == 1 {
				paramType := funcType.In(0).Elem()
				if param := pickRequest(c, paramType); param != nil {
					rets = funcValue.Call(valOf(param))
				}
			}
			postResponse(rets, c)
		}
	}
	if mode == ModeGin {
		return func(c *gin.Context) {
			c = InitRequest(c)
			var rets []reflect.Value
			if paramNum == 0 {
				panic("ModeGin路由响应的第一个参数类型必须为 *gin.Context")
			} else if paramNum == 1 {
				rets = funcValue.Call(valOf(c))
			} else if paramNum == 2 {
				paramType := funcType.In(1).Elem()
				if param := pickRequest(c, paramType); param != nil {
					rets = funcValue.Call(valOf(c, param))
				}
			}
			postResponse(rets, c)
		}
	}
	if mode == ModeGorm {
		return func(c *gin.Context) {
			c = InitRequest(c)
			if paramNum == 0 {
				panic("ModeGorm路由响应的第一个参数类型必须为 *gorm.DB")
			} else if paramNum == 1 {
				transaction(&funcValue, c, mode, nil)
			} else if paramNum == 2 {
				paramType := funcType.In(1).Elem()
				if param := pickRequest(c, paramType); param != nil {
					transaction(&funcValue, c, mode, param)
				}
			}
		}
	}
	if mode == ModeGinGorm {
		return func(c *gin.Context) {
			c = InitRequest(c)
			// fmt.Println("dao:", c.Value(common.UserType))
			if paramNum == 2 {
				transaction(&funcValue, c, mode, nil)
			} else if paramNum == 3 {
				paramType := funcType.In(2).Elem()
				if param := pickRequest(c, paramType); param != nil {
					transaction(&funcValue, c, mode, param)
				}
			} else {
				panic("ModeGinGorm路由响应的前两个参数类型必须分别为 *gin.Context, *gorm.DB")
			}
		}
	}

	panic("不支持的包裹模式")
}

func InitRequest(ctx *gin.Context) *gin.Context {
	TempCtx := request.CreateCtx()
	// defer utils.Recover(TempCtx, "请求处理异常")
	defer sentry.Recover()
	ctx.Set(common.TrackId, request.GetTrackId(TempCtx))
	cli.RequestStart(ctx)

	return ctx
}

func valOf(i ...any) []reflect.Value {
	var rt []reflect.Value
	for _, i2 := range i {
		if i2 != nil {
			rt = append(rt, reflect.ValueOf(i2))
		}
	}

	return rt
}

// 提取请求参数
func pickRequest(ctx *gin.Context, paramType reflect.Type) any {
	param := reflect.New(paramType).Interface()
	var err error
	if ctx.Request.Method == "GET" || ctx.Request.Method == "DELETE" {
		err = ctx.ShouldBindQuery(param)
	} else if ctx.Request.Method == "POST" || ctx.Request.Method == "PUT" {
		err = ctx.ShouldBindBodyWith(param, binding.JSON)
	}
	fmt.Println("aaa")
	errorInfo := utils.GetValidMsg(validate.Entity.Struct(param), param) // 处理错误信息
	if errorInfo != "" {
		response.InvalidParams(ctx, errors.New(errorInfo))
	} else if err != nil {
		response.InvalidParams(ctx, err)
	} else {
		return param
	}
	return nil
}

// 返回响应结果
func postResponse(rets []reflect.Value, c *gin.Context) {

	if len(rets) > 1 {
		res1 := rets[0].Interface()
		res2 := rets[1]
		err, ok := res2.Interface().(error)
		if ok {
			response.Failure(c, err)
		} else {
			response.Success(c, res1)
		}
		return
	}
	if len(rets) > 0 {
		res1 := rets[0].Interface()
		response.Success(c, res1)

		return
	}
}

func transaction(funcValue *reflect.Value, ctx *gin.Context, mode wrapMode, param any) {
	// 业务处理结果
	var (
		res     any
		autoRes *response.Response
	)
	// ctx, _ := context.WithTimeout(c, 30*time.Second)
	tx := cli.Db.Client.WithContext(ctx)

	// 执行业务逻辑
	var rets []reflect.Value
	if mode == ModeGorm {
		rets = funcValue.Call(valOf(tx, param))
	} else if mode == ModeGinGorm {
		rets = funcValue.Call(valOf(ctx, tx, param))
	}

	// 读取业务结果
	if len(rets) > 0 {
		res = rets[0].Interface()
	}

	// 判断业务是否出错
	if len(rets) > 1 {
		ret := rets[1]
		err, ok := ret.Interface().(error)
		if ok {
			if e, ok1 := err.(*response.Response); ok1 {
				autoRes = e
			}
			if autoRes != nil {
				if autoRes.Code == 0 {
					autoRes.Code = response.CodeBackend
				}
				response.FailureCode(ctx, autoRes.Code, autoRes.Msg, autoRes.Data)
				return
			} else {
				response.Failure(ctx, err)
				return
			}
		}

	}

	response.Success(ctx, res)

}
