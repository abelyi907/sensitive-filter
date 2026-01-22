// 调用系统命令并获得结果
package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/text/gstr"
	"golang.org/x/text/encoding/simplifiedchinese"
)

/**

  调用示例(请在cmd里执行，不要在git base里执行, 执行脚本时，请执行bat文件):
  func do(content string) {
  	fmt.Println(content)
     // 还可以进行其它处理
  }

  	//err := utility.ReadRspAll(ctx, exePath, "", do, do) // 一次性获取全部结果
  	err := utility.ReadRspByLine(ctx, exePath, "", do, do) // 逐行获取结果
  	if err != nil {
  		fmt.Println("执行程序时出错:" + err.Error())
  	}

  	fmt.Println("任务完成....")

*/

type Charset string

const (
	UTF8    = Charset("UTF-8")
	GB18030 = Charset("GB18030")
)

func coverString(origin string, charset Charset) string {
	if utf8.ValidString(origin) {
		return origin
	} else {
		return ConvertByteToString([]byte(origin), charset)
	}
}

// 执行的有可能是exe,bat或一条命令
func checkCmd(exePath string) error {
	if exePath == "" {
		return errors.New("task is empty")
	}

	return nil
}

// 添加一个新的辅助函数来设置隐藏窗口属性
func setHideWindow(cmd *exec.Cmd) {
	if runtime.GOOS == "windows" {
		if cmd.SysProcAttr == nil {
			cmd.SysProcAttr = &syscall.SysProcAttr{}
		}
		// 使用反射来设置字段，避免编译错误
		v := reflect.ValueOf(cmd.SysProcAttr).Elem()
		if hideWindowField := v.FieldByName("HideWindow"); hideWindowField.IsValid() && hideWindowField.CanSet() {
			hideWindowField.SetBool(true)
		}
	}
}

func DoCommand(ctx *gin.Context, arg string) (string, error) {
	// 执行 PowerShell 命令并隐藏窗口
	cmd := exec.Command("powershell.exe", "-Command", arg) // 示例：获取当前日期
	setHideWindow(cmd)                                     // 设置隐藏窗口

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return "", err
	}

	return string(output), nil
}
func execCmdWin(ctx *gin.Context, exePath, arg string) (string, error) {
	if err := checkCmd(exePath); err != nil {
		return "", err
	}
	arr := []string{"/C"}
	arr = append(arr, fmt.Sprintf(`%s %s`, exePath, arg))
	cmd := exec.Command("cmd", arr...)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		fmt.Println("执行程序时出错:" + out.String() + ":")
		rsp := coverString(stderr.String(), GB18030)
		return rsp, err
	}
	rsp := coverString(out.String(), GB18030)
	return gstr.TrimRight(rsp), err
}

func execCmdLinux(ctx *gin.Context, exePath, arg string) (string, error) {
	cmd := exec.Command("bash", "-c", exePath+" "+arg)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return stderr.String(), err
	}
	return out.String(), nil

}

func Exec(ctx *gin.Context, exePath, arg string) (string, error) {
	if err := checkCmd(exePath); err != nil {
		return "", err
	}

	switch runtime.GOOS {
	case "darwin":
	case "windows":
		return execCmdWin(ctx, exePath, arg)
	case "linux":
		return execCmdLinux(ctx, exePath, arg)
	}
	return "", nil
}

// ConvertByteToString ConvertByte2String 执行转码
func ConvertByteToString(byte []byte, charset Charset) string {
	var str string
	switch charset {
	case GB18030:
		var decodeBytes, _ = simplifiedchinese.GB18030.NewDecoder().Bytes(byte)
		str = string(decodeBytes)
	case UTF8:
		fallthrough
	default:
		str = string(byte)
	}
	return str
}

// windows路径下的命令格式化，有些命令在windows下执行时，需要先进入命令所在目录才能执行
func CmdOrderFormatWindows(orderFile string) string {
	path := filepath.Dir(orderFile)
	return fmt.Sprintf(`start /D %s %s`, path, orderFile)
}
