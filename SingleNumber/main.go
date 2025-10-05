package main

import "fmt"

/**
 * 只出现一个数字
 * 题目：给你一个 非空 整数数组 nums ，除了某个元素只出现一次以外，
 * 其余每个元素均出现两次。找出那个只出现了一次的元素。
 */
func singleNumber(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	}
	count := 0
	// 采用异或的方式：相同为0不同为本身
	for _, num := range nums {
		count ^= num
	}
	return count
}

func main() {
	//nums := []int{2, 2, 1}
	//nums := []int{4, 1, 2, 1, 2}
	nums := []int{1}
	fmt.Printf("数组：%v, 只出现一次的元素为：%d\n", nums, singleNumber(nums))
}
