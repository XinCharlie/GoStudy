package main

import (
	"fmt"

	"GoStudy/Task1"
	"GoStudy/Task2"
)

func main() {
	RunTask1()
	RunTask2()
}

func RunTask1() {
	// 控制流程 1.只出现一次的数字：
	Task1.WhichIsOnce()
	// 控制流程 2. 回文数
	input := 1221
	isOrNot := Task1.IsPalindrome(input)
	fmt.Printf("The IsPalindrome predicate for %v input is %v", input, isOrNot)

	// 字符串 1. 有效的括号
	fmt.Printf("表达式%v是否是有效括号的结果是%v\n", "()", Task1.IsValidBraces("()"))         // true
	fmt.Printf("表达式%v是否是有效括号的结果是%v\n", "()[]{}", Task1.IsValidBraces("()[]{}")) // true
	fmt.Printf("表达式%v是否是有效括号的结果是%v\n", "(]", Task1.IsValidBraces("(]"))         // false
	fmt.Printf("表达式%v是否是有效括号的结果是%v\n", "([)]", Task1.IsValidBraces("([)]"))     // false
	fmt.Printf("表达式%v是否是有效括号的结果是%v\n", "{[]}", Task1.IsValidBraces("{[]}"))     // true
	// 字符串 2. 最长公共前缀
	longestCommonPrefixTestCases := [][]string{
		{"flower", "flow", "flight"},
		{"dog", "racecar", "car"},
		{"", "b"},
		{"a"},
		{"ab", "a"},
	}
	for i, strs := range longestCommonPrefixTestCases {
		result := Task1.LongestCommonPrefix(strs)
		fmt.Printf("测试用例 %d: %v -> \"%s\"\n", i+1, strs, result)
	}

	// 基本值类型 1.加一
	addOneTestCases := [][]int{
		{1, 2, 3},
		{4, 3, 2, 1},
		{9},
		{9, 9},
		{8, 9, 9},
		{0},
		{1, 9, 9},
	}

	for _, digits := range addOneTestCases {
		// 创建副本，避免修改原测试用例
		testCase := make([]int, len(digits))
		copy(testCase, digits)

		result := Task1.AddOne(testCase)
		fmt.Printf("%v -> %v\n", digits, result)
	}

	// 引用类型：切片 1.删除有序数组中的重复项
	distinctTestCases := [][]int{
		{1, 1, 2},
		{0, 0, 1, 1, 1, 2, 2, 3, 3, 4},
		{1, 2, 3},
		{1},
		{},
	}

	for _, nums := range distinctTestCases {
		// 创建副本，避免修改原测试用例
		testNums := make([]int, len(nums))
		copy(testNums, nums)

		k := Task1.RemoveDuplicates(testNums)
		fmt.Printf("原数组: %v\n", nums)
		fmt.Printf("去重后: %v (长度: %d)\n", testNums[:k], k)
		fmt.Println()
	}

	// 引用类型：切片 2.合并区间
	testCases := [][][]int{
		{{1, 3}, {2, 6}, {8, 10}, {15, 18}},
		{{1, 4}, {4, 5}},
		{{1, 4}, {0, 4}},
		{{1, 4}, {2, 3}},
		{{1, 4}, {0, 2}, {3, 5}},
		{{2, 3}, {4, 5}, {6, 7}, {8, 9}, {1, 10}},
	}

	for i, intervals := range testCases {
		result := Task1.Merge(intervals)
		fmt.Printf("测试用例 %d:\n", i+1)
		fmt.Printf("输入: %v\n", intervals)
		fmt.Printf("输出: %v\n\n", result)
	}

	//
	twoSumTestCases := []struct {
		nums   []int
		target int
	}{
		{[]int{2, 7, 11, 15}, 9},
		{[]int{3, 2, 4}, 6},
		{[]int{3, 3}, 6},
		{[]int{1, 2, 3, 4, 5}, 10},
	}

	for i, tc := range twoSumTestCases {
		result := Task1.TwoSum(tc.nums, tc.target)
		fmt.Printf("测试用例 %d:\n", i+1)
		fmt.Printf("数组: %v, 目标值: %d\n", tc.nums, tc.target)
		fmt.Printf("结果: %v\n\n", result)
	}
}

func RunTask2() {
	// 指针 1.
	number := 11
	origin := number
	ret := Task2.Pass(&number)
	fmt.Printf("The number %v was updated to %v \n", origin, *ret)

	// 指针 2.
	numbers := []int{1, 3, 5, 7, 9}
	retSlice := Task2.Multiply(&numbers)
	fmt.Printf("The numbers was updated to %v \n", *retSlice)

	// Goroutine 1.
	Task2.RunGoRoutine()
	// Goroutine 2.
	tasks := []func(int) int{
		func(input int) int {
			return input * 2
		},
		func(input int) int {
			return input * 3
		},
		func(input int) int {
			return input * 4
		},
	}
	Task2.ScheduleGo(&tasks)

	// 面向对象 1.
	rect := Task2.Rectangle{Width: 5.0, Height: 3.0}
	circle := Task2.Circle{Radius: 4.0}
	shapes := []Task2.Shape{rect, circle}

	for _, shape := range shapes {
		switch shape.(type) {
		case Task2.Rectangle:
			fmt.Printf("形状: %v\n", "Rectangle")
		case Task2.Circle:
			fmt.Printf("形状: %v\n", "Circle")
		default:
			fmt.Printf("形状: 未知类型\n")
		}
		fmt.Printf("面积: %.2f\n", shape.Area())
		fmt.Printf("周长: %.2f\n", shape.Perimeter())
		fmt.Println("---")
	}

	// 面向对象 2.
	person := &Task2.Employee{
		Person: Task2.Person{
			Name: "John",
			Age:  "40",
		},
		EmployeeID: "111",
	}
	person.PrintInfo()

	// Goroutine 1.
	Task2.GoroutineChan()
	// Goroutine 2.
	Task2.GoroutineBuffer()

	// 锁机制 1.
	Task2.Increment()
	// 锁机制 2.
	Task2.IncrementAtomic()
}
