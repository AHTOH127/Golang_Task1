package main

import (
	"fmt"
	"sort"
)

/*
 * 数组合并：
 * 以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
 * 请你合并所有重叠的区间，并返回一个不重叠的区间数组，
 * 该数组需恰好覆盖输入中的所有区间。可以先对区间数组按照区间的起始位置进行排序，
 * 然后使用一个切片来存储合并后的区间，遍历排序后的区间数组，将当前区间与切片中最后一个区间进行比较，
 * 如果有重叠，则合并区间；如果没有重叠，则将当前区间添加到切片中。
 */
func merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return [][]int{}
	}
	// 按照区间的起始位置进行排序
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})
	// 初始化结果切片，放入第一个区间
	result := [][]int{intervals[0]}
	// 遍历剩余区间
	for i := 1; i < len(intervals); i++ {
		// 获取结果切片中最后一个区间
		last := result[len(result)-1]
		// 当前区间
		current := intervals[i]
		// 如果当前区间的起始位置小于等于最后一个区间的结束位置，说明有重叠
		if current[0] <= last[1] {
			// 合并区间，取两个区间结束位置的最大值
			if current[1] > last[1] {
				last[1] = current[1]
			}
		} else {
			// 没有重叠，直接添加到结果切片
			result = append(result, current)
		}
	}
	return result
}

func main() {
	intervals := [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}
	result := merge(intervals)
	fmt.Printf("原区间: %v, 合并后: %v\n", intervals, result)
}
