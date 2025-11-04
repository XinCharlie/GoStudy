package Task1

// 给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
func AddOne(digits []int) []int {
	n := len(digits)

	// 从最后一位开始加1
	for i := n - 1; i >= 0; i-- {
		// 当前位加1
		digits[i]++

		// 如果加1后小于10，没有进位，直接返回
		if digits[i] < 10 {
			return digits
		}

		// 否则，当前位设为0，进位1到前一位
		digits[i] = 0
	}

	// 如果循环结束还有进位（即最高位也产生了进位）
	// 需要在数组最前面添加1
	result := make([]int, n+1)
	result[0] = 1
	return result
}
