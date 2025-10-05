package main

import (
	"fmt"
)

/**
 * 给定一个表示 大整数 的整数数组 digits，其中 digits[i] 是整数的第 i 位数字。
 * 这些数字按从左到右，从最高位到最低位排列。这个大整数不包含任何前导 0。
 * 将大整数加 1，并返回结果的数字数组。
 */
func plusOne(digits []int) []int {
	length := len(digits)
	// 反向遍历从个位开始处理
	for i := length - 1; i >= 0; i-- {
		// 当前位+1
		digits[i]++
		// 没有进位
		if digits[i] < 10 {
			return digits
		}
		// 进位，本位0
		digits[i] = 0
	}
	return append([]int{1}, digits...)
}

func main() {
	//digits := []int{9}
	digits := []int{4, 3, 2, 1}
	result := plusOne(append([]int{}, digits...))
	fmt.Printf("原数组为：%v, 新数组为：%v \n", digits, result)
}
