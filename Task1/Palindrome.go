package Task1

func IsPalindrome(x int) bool {
	// 特殊情况处理：
	// 1. 负数不是回文数
	// 2. 以0结尾但不是0本身的数不是回文数
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}

	reversedHalf := 0
	// 当原始数字大于反转后的数字时，继续反转
	for x > reversedHalf {
		// 将x的最后一位加到reversedHalf的末尾
		reversedHalf = reversedHalf*10 + x%10
		// 移除x的最后一位
		x /= 10
	}

	// 对于偶数位数：x == reversedHalf
	// 对于奇数位数：x == reversedHalf/10（去掉中间位）
	return x == reversedHalf || x == reversedHalf/10
}
