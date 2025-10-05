package main

import (
	"fmt"
	"strconv"
)

/**
 * 判断回文数：
 * 给你一个整数 x ，如果 x 是一个回文整数，返回 true ；否则，返回 false 。
 */
func isPalindrome(x int) bool {
	// 负数不是回文数
	if x < 0 {
		return false
	}

	// 数字转换成字符串
	str := strconv.Itoa(x)

	// 遍历字符串并进行首尾判断，首尾相同返回true否则返回false
	for i := 0; i < len(str)/2; i++ {
		if str[i] != str[len(str)-i-1] {
			return false
		}
	}

	return true
}

func main() {
	number := 131
	fmt.Printf("数字 %d 是回文数吗? %v \n", number, isPalindrome(number))
}
