package main

import "fmt"

// 有效括号
func effectiveParentheses(str string) bool {
	// 采用“栈”的方式进行匹配判断
	stack := []string{}

	for _, s := range str {
		switch s {
		case '(':
			stack = append(stack, string(')'))
		case '{':
			stack = append(stack, string('}'))
		case '[':
			stack = append(stack, string(']'))
		default:
			if len(stack) == 0 || stack[len(stack)-1] != string(s) {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}

func main() {
	//str := "()[]{}"
	str := "(]"
	fmt.Printf("字符串 \"%s\" 是否有效? %v\n", str, effectiveParentheses(str))
}
