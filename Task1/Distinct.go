package Task1

// 给你一个有序数组 nums ，请你原地删除重复出现的元素，使每个元素只出现一次，
// 返回删除后数组的新长度。不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
// 可以使用双指针法，一个慢指针 i 用于记录不重复元素的位置，一个快指针 j 用于遍历数组，
// 当 nums[i] 与 nums[j] 不相等时，将 nums[j] 赋值给 nums[i + 1]，并将 i 后移一位。

func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	// 使用双指针法
	// slow指针表示当前唯一元素应该放置的位置
	slow := 0

	// fast指针遍历整个数组
	for fast := 1; fast < len(nums); fast++ {
		// 如果当前元素与slow位置的元素不同，说明找到了新的唯一元素
		if nums[fast] != nums[slow] {
			// 将slow指针后移
			slow++
			// 将新元素放到slow位置
			nums[slow] = nums[fast]
		}
		// 如果相同，fast继续向后移动，slow保持不变
	}

	// 返回唯一元素的个数，slow是索引，所以需要+1
	return slow + 1
}
