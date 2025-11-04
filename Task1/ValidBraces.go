package Task1

// 考察：字符串处理、栈的使用 题目：给定一个只包括 '('，')'，'{'，'}'，'['，']' 的字符串，判断字符串是否有效
func IsValidBraces(s string) bool {
	// 使用栈来存储左括号
	stack := make([]rune, 0)

	// 创建括号映射表，用于快速查找匹配的括号
	bracketMap := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	// 遍历字符串中的每个字符
	for _, char := range s {
		// 如果是左括号，压入栈中
		if char == '(' || char == '{' || char == '[' {
			stack = append(stack, char)
		} else {
			// 如果是右括号，检查栈是否为空
			if len(stack) == 0 {
				return false
			}

			// 获取栈顶元素
			top := stack[len(stack)-1]

			// 检查栈顶元素是否与当前右括号匹配
			if top != bracketMap[char] {
				return false
			}

			// 弹出栈顶元素（匹配成功）
			stack = stack[:len(stack)-1]
		}
	}

	// 如果栈为空，说明所有括号都正确匹配
	return len(stack) == 0
}
