package main

import "fmt"

/**
 * 两数之和：
 * 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
 */
func twoSum(nums []int, target int) []int {
	// 键为数字值，值为数字在数组中的索引
	numMap := make(map[int]int)
	for i, num := range nums {
		// 计算互补数字
		complement := target - num
		// 检查互补数字是否已在哈希表中
		if _, exists := numMap[complement]; exists {
			// 找到则返回这两个数字
			return []int{complement, num}
		}
		// 未找到则将当前数字存入map
		numMap[num] = i
	}
	return []int{}
}

func main() {
	nums := []int{2, 7, 11, 15}
	target := 9
	result := twoSum(nums, target)
	fmt.Printf("数组: %v, 目标值: %d, 和为目标值的两个数: %v\n", nums, target, result)
}
