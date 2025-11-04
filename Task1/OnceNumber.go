package Task1

import "fmt"

// 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
// 可以使用 for 循环遍历数组，结合 if 条件判断和 map 数据结构来解决，
// 例如通过 map 记录每个元素出现的次数，然后再遍历 map 找到出现次数为1的元素。
func WhichIsOnce() {
	numberCount := make(map[int]int)
	arr := [...]int{1, 1, 2, 2, 3, 3, 4, 4, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10}
	for i := range len(arr) {
		numberCount[arr[i]] = numberCount[arr[i]] + 1
	}

	for i, j := range numberCount {
		if j == 1 {
			fmt.Println("The element occurred onece is:", i)
		}
	}
}
