package main

import "fmt"

/**
 * 最长公共前缀
 */
func longestCommonPrefix(strSlice []string) string {
	if len(strSlice) == 0 {
		return ""
	}
	// 以第一个字符串为基准，遍历每个字符位置
	for i := 0; i < len(strSlice[0]); i++ {
		// 取出当前位置的字符
		char := strSlice[0][i]

		// 与其他所有字符串的相同位置比较
		for j := 1; j < len(strSlice); j++ {
			// 如果超出某个字符串的长度，或字符不匹配，返回当前前缀
			if i >= len(strSlice[j]) || strSlice[j][i] != char {
				return strSlice[0][:i]
			}
		}
	}

	// 所有字符串都匹配第一个字符串的所有字符
	return strSlice[0]
}

func main() {
	strSlice := []string{"flower", "flow", "flight"}
	fmt.Printf("字符串数组: %v, 最长公共前缀: \"%s\"\n", strSlice, longestCommonPrefix(strSlice))
}
