package utils

import (
	"Server/framework/db"
	"context"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"log"
	"time"
)

// 获取配置文件里的参数,path支持.层级目录,
// 需要在项目启动的时候，指定配置文件地址: g.Cfg().GetAdapter().(*gcfg.AdapterFile).SetFileName(configPath)
func GetEnv(path string) *gvar.Var {
	rsp, _ := g.Cfg().Get(context.Background(), path)
	return rsp
}

func GetEnvString(path string) string {
	rsp := GetEnv(path)
	return rsp.String()
}

func GetEnvStrings(path string) []string {
	rsp := GetEnv(path)
	return rsp.Strings()
}

func GetEnvBool(path string) bool {
	rsp := GetEnv(path)
	return rsp.Bool()
}

func GetEnvInt(path string, nums ...int) int {
	rsp := GetEnv(path)
	if rsp.Int() == 0 && len(nums) > 0 {
		return nums[0]
	}
	return rsp.Int()
}

func GetEnvDuration(path string, nums ...int) time.Duration {
	rsp := GetEnv(path)
	if rsp.Int() == 0 && len(nums) > 0 {
		return gconv.Duration(nums[0])
	}
	return rsp.Duration()
}

func GetEnvUint(path string, nums ...uint) uint {
	rsp := GetEnv(path)
	if rsp.Uint() == 0 && len(nums) > 0 {
		return nums[0]
	}
	return rsp.Uint()
}

// 当error不为空时，返回失败,error只保留错误信息，不保存上下文
func FailOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err.Error())
	}
}

// 把多种搜索条件转换成json格式，以便传递给数据库调用
func CompareSearchToJson(req db.ReqList) string {
	type compare struct {
		SearchType string `json:"search_type"`
		Col        string `json:"col"`
		Param1     any    `json:"param1"`
		Param2     any    `json:"param2"`
	}
	var compares []compare

	for _, v := range req.SearchBetweenAnd {
		arr := gstr.Split(v, ",")
		if len(arr) != 3 {
			continue
		}
		compares = append(compares, compare{
			SearchType: "search_between_and",
			Col:        arr[0],
			Param1:     arr[1],
			Param2:     arr[2],
		})
	}

	for _, v := range req.SearchBetweenOr {
		arr := gstr.Split(v, ",")
		if len(arr) != 3 {
			continue
		}
		compares = append(compares, compare{
			SearchType: "search_between_or",
			Col:        arr[0],
			Param1:     arr[1],
			Param2:     arr[2],
		})
	}

	for _, v := range req.SearchContainsOr {
		arr := gstr.Split(v, ",")
		if len(arr) != 2 {
			continue
		}
		compares = append(compares, compare{
			SearchType: "search_contains_or",
			Col:        arr[0],
			Param1:     arr[1],
		})
	}

	for _, v := range req.SearchContainsAnd {
		arr := gstr.Split(v, ",")
		if len(arr) != 2 {
			continue
		}
		compares = append(compares, compare{
			SearchType: "search_contains_and",
			Col:        arr[0],
			Param1:     arr[1],
		})
	}

	for _, v := range req.SearchEqualOr {
		arr := gstr.Split(v, ",")
		if len(arr) != 2 {
			continue
		}
		compares = append(compares, compare{
			SearchType: "search_equal_or",
			Col:        arr[0],
			Param1:     arr[1],
		})
	}

	for _, v := range req.SearchEqualAnd {
		arr := gstr.Split(v, ",")
		if len(arr) != 2 {
			continue
		}
		compares = append(compares, compare{
			SearchType: "search_equal_and",
			Col:        arr[0],
			Param1:     arr[1],
		})
	}

	for k, v := range req.SortKey {
		sort := "desc"
		if len(req.SortVal) >= k {
			sort = req.SortVal[k]
		}
		compares = append(compares, compare{
			SearchType: "search_order",
			Col:        v,
			Param1:     sort,
		})
	}

	return gconv.String(compares)

}
