package Task1

// 基础两数之和考察：数组遍历、map使用
// 题目：给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数

func TwoSum(nums []int, target int) []int {
	// 创建哈希表存储数字和对应的索引
	numMap := make(map[int]int)

	for i, num := range nums {
		// 计算需要的补数
		complement := target - num

		// 检查补数是否在哈希表中
		if idx, exists := numMap[complement]; exists {
			return []int{idx, i}
		}

		// 将当前数字和索引存入哈希表
		numMap[num] = i
	}

	return nil
}
