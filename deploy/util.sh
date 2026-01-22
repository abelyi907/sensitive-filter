#!/bin/bash
# 使用:设此文件名为:fun.sh
# 在另外的shell文件中引入此文件:  source fun.sh
# 调用函数: print_green 'hello'  和  pause


# 黑色=30，红色=31，绿色=32，黄色=33，蓝色=34，洋红=35，青色=36，白色=37
function print_green {
        echo -e "\e[1;32m" $1 "\e[0m"
        return
}

function print_red {
        echo -e "\e[1;31m" $1 "\e[0m"
        return
}

function print_yellow {
        echo -e "\e[1;33m" $1 "\e[0m"
        return
}

#洋红色
function print_magenta {
        echo -e "\e[1;35m" $1 "\e[0m"
        return
}

#洋红色
function print_blue {
        echo -e "\e[1;34m" $1 "\e[0m"
        return
}

#青色
function print_cyan {
        echo -e "\e[1;36m" $1 "\e[0m"
        return
}

#白色
function print_write {
        echo -e "\e[1;37m" $1 "\e[0m"
        return
}
#白色
function print_black {
        echo -e "\e[1;30m" $1 "\e[0m"
        return
}

function check_git() {
  gitClash=$(find . -type f \( -name "*.go" -o -name "*.vue" -o -name "*.php" \) -exec grep -Hn "<<<<<<< HEAD" {} \; |wc -l )
  if [[ $gitClash -gt 0 ]]; then
    print_red "请解决git冲突再发布!"
    quit
  fi

}

pause()
{
	echo "输入任意键退出..."
	read -n1 -s key
	exit 1
}

quit()
{
	exit 1
}

