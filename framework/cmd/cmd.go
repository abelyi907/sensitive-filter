// 调用系统命令并获得结果
package cmd

import (
	"Server/framework/constant"
	"Server/framework/log"
	mq "Server/framework/mq_watermill"
	"bufio"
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
	"github.com/gogf/gf/v2/util/gconv"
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

// 等待命令完成后，一次性获取结果
func ReadRspAll(ctx *gin.Context, exePath, arg string, receive *mq.Msg, successFun constant.CallBackFunc, failedFail constant.CallBackFunc) (string, error) {
	if err := checkCmd(exePath); err != nil {
		return "", err
	}
	arr := []string{"/C"}
	arr = append(arr, fmt.Sprintf(`%s %s`, exePath, arg))
	cmd := exec.Command("cmd", arr...)
	// cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		rsp := coverString(stderr.String(), GB18030)
		if failedFail != nil {
			_ = failedFail(ctx, receive, rsp)
		}
		return rsp, err
	}
	rsp := coverString(out.String(), GB18030)

	if successFun != nil {
		err = successFun(ctx, receive, rsp)
	}
	return gstr.TrimRight(rsp), err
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

// ReadRspByLine 获得执行命令的内容(逐行返回)
func ReadRspByLine(ctx *gin.Context, exePath, arg string, receive *mq.Msg, successFun constant.CallBackFunc, failedFail constant.CallBackFunc) (string, error) {
	if err := checkCmd(exePath); err != nil {
		return "", err
	}

	switch runtime.GOOS {
	case "darwin":
	case "windows":
		return ReadInWindowByLine(ctx, fmt.Sprintf("%s %s", exePath, arg), receive, successFun, failedFail)
	case "linux":
		// todo
	}
	return "", nil
}

// windows下执行命令, 逐行返回,每获取一行，就会调用一次successFun，如果出错，就会调用一次failedFail
func ReadInWindowByLine(ctx *gin.Context, exePath string, receive *mq.Msg, successFun constant.CallBackFunc, failedFail constant.CallBackFunc) (string, error) {
	cmd := exec.Command("cmd.exe", "/C", exePath)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("执行出错:%s ,err:%s", exePath, err.Error())
	}
	_, err = cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("执行出错:%s ,err:%s", exePath, err.Error())
	}
	// 启动命令
	if err = cmd.Start(); err != nil {
		fmt.Println("启动命令错误:", exePath, err)
		return "", err
	}

	s := bufio.NewScanner(stdout)
	var rsp []string
	rspStr := coverString(s.Text(), GB18030)
	for s.Scan() {
		msg := coverString(s.Text(), GB18030)
		rsp = append(rsp, msg)
		// if successFun != nil {
		// 	if err = successFun(ctx, receive, msg); err != nil {
		// 		log.Infof(ctx, "执行命令成功:%s, 执行成功回调函数失败:%s", exePath, err.Error())
		// 	}
		// }
		rspStr += msg
		fmt.Println(msg)
	}

	// 检查扫描过程中是否出现错误
	if err = s.Err(); err != nil {
		log.Warnf(ctx, "调用执行程序%s , 扫描过程中发生错误:%s", exePath, err.Error())
		if failedFail != nil {
			if err = failedFail(ctx, receive, err.Error()); err != nil {
				log.Warnf(ctx, "执行命令失败:%s, 执行失败回调函数失败:%s", exePath, err.Error())
			}
		}

		return "", err
	}

	// 等待命令执行完毕
	if err = cmd.Wait(); err != nil {
		log.Warnf(ctx, "等待执行命令%s , 执行完毕错误:%s, 输出内容:%s", exePath, err.Error(), rspStr)
		return "", err
	}

	return gconv.String(rsp), nil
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
