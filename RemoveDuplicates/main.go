package main

import "fmt"

/**
 * 删除重复项
 * 给你一个有序数组 nums ，请你原地删除重复出现的元素，
 * 使每个元素只出现一次，返回删除后数组的新长度。
 * 不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
 * 可以使用双指针法，一个慢指针 i 用于记录不重复元素的位置，一个快指针 j 用于遍历数组，
 * 当 nums[i] 与 nums[j] 不相等时，将 nums[j] 赋值给 nums[i + 1]，并将 i 后移一位。
 */
func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	// 慢指针：记录不重复元素位置，从0开始
	i := 0
	// 快指针：遍历数组，从1开始
	for j := 1; j < len(nums); j++ {
		if nums[j] != nums[i] { // 快慢指针元素不相等时,慢指针向前移动
			i++
			nums[i] = nums[j] // 快 -> 慢 赋值
		}
	}
	return i + 1
}

func main() {
	nums := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	original := make([]int, len(nums))
	copy(original, nums)
	length := removeDuplicates(nums)
	fmt.Printf("原数组: %v, 去重后长度: %d, 去重后前%d个元素: %v\n", original, length, length, nums[:length])
}
