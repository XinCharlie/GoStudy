package Task1

func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	// 遍历第一个字符串的每个字符
	for i := 0; i < len(strs[0]); i++ {
		currentChar := strs[0][i]

		// 检查其他字符串在相同位置的字符
		for j := 1; j < len(strs); j++ {
			// 如果当前字符串长度不够，或者字符不匹配
			if i >= len(strs[j]) || strs[j][i] != currentChar {
				return strs[0][:i]
			}
		}
	}

	return strs[0]
}
