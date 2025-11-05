package main

import (
	"fmt"

	"GoStudy/Task1"
	"GoStudy/Task2"
	"GoStudy/Task3"
)

func main() {
	RunTask1()
	RunTask2()
	RunTask3()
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

func RunTask3() {
	Task3.InitDB()
	defer func() {
		sqlDB, _ := Task3.PostgresDb.DB()
		sqlDB.Close()
	}()

	// 示例操作
	fmt.Println("=== GORM PostgreSQL CRUD Demo ===")

	// 创建学生
	_, err := Task3.CreateStudent("张三", 20, "三年级")
	if err != nil {
		fmt.Println("Create error:", err)
	}

	ss, err := Task3.GetStudents(18)
	if err != nil {
		fmt.Println("Query error:", err)
	}
	fmt.Println("Students count for age>18:", len(ss))

	_, upderr := Task3.UpdateStudentGrade("张三", "四年级")
	if upderr != nil {
		fmt.Println("Update error:", err)
	} else {
		fmt.Printf("Update student %v grade to %v succeed\n", "张三", "四年级")
	}

	rows, err := Task3.HardDeleteStudent(15)
	if err != nil {
		fmt.Println("Delete error:", err)
	} else {
		fmt.Printf("Deleted students %v age<15 succeed\n", rows)
	}

	var moneyAmount float64 = 100
	err = Task3.TransferMoneyWithRollback(Task3.PostgresDb, 1, 2, moneyAmount)
	if err != nil {
		fmt.Println("Transfer Money error:", err)
	} else {
		fmt.Printf("Transfer Money amount %v from %v to %v succeed!\n", moneyAmount, 1, 2)
	}
	moneyAmount = 5000
	// 账户余额不足: 当前余额 2500.00, 需要金额 5000.00
	err = Task3.TransferMoneyWithRollback(Task3.PostgresDb, 1, 2, moneyAmount)
	if err != nil {
		fmt.Println("Transfer Money error:", err)
	} else {
		fmt.Printf("Transfer Money amount %v from %v to %v succeed!\n", moneyAmount, 1, 2)
	}

	// Sqlx入门  题目1：使用SQL扩展库进行查询
	err = Task3.InitSqlxDB()
	if err != nil {
		fmt.Println("初始化SqlxDB失败:", err)
	}
	err = Task3.CreateSampleData()
	if err != nil {
		fmt.Println("创建SampleData失败:", err)
	}

	Employees, err := Task3.GetTechDepartmentEmployees()
	if err != nil {
		fmt.Println("查找Employee失败:", err)
	} else {
		fmt.Printf("找到 %d 名技术部员工\n", len(Employees))
	}

	Employee, err := Task3.GetHighestPaidEmployee()
	if err != nil {
		fmt.Println("查找最高薪水的Employee失败:", err)
	} else {
		fmt.Printf("工资最高的员工: %s, 工资: %.2f\n", Employee.Name, Employee.Salary)
	}

	// Sqlx入门  题目2：实现类型安全映射
	err = Task3.CreateSampleBooks(Task3.SqlxDb)
	if err != nil {
		fmt.Println("创建SampleBooks失败:", err)
	}
	books, err := Task3.GetExpensiveBooks(Task3.SqlxDb, 50)
	if err != nil {
		fmt.Println("查找价格大于50的书籍失败:", err)
	} else {
		fmt.Printf("查找价格大于50的书籍成功，数量%v\n", len(books))
	}

	// 进阶gorm 题目1：模型定义
	err = Task3.CreateAdditionalIndexes(Task3.PostgresDb)
	if err != nil {
		fmt.Println("创建额外索引失败: %w", err)
	}
	needInitData := false
	if needInitData {
		err = Task3.CreateBlobSampleData(Task3.PostgresDb)
		if err != nil {
			fmt.Println("创建BlobSampleData失败:", err)
		}
	}

	// 进阶gorm 题目2：关联查询
	user, err := Task3.GetUserPostsWithComments(Task3.PostgresDb, 2) // 查询用户ID为1的数据
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
		return
	}

	fmt.Printf("用户 %s 的文章列表:\n", user.Username)
	for _, post := range user.Posts {
		fmt.Printf(" - 文章《%s》(%d条评论):\n", post.Title, len(post.Comments))
		for _, comment := range post.Comments {
			commentUser := "匿名用户"
			if comment.User != nil {
				commentUser = comment.User.Username
			}
			fmt.Printf("   * %s: %s\n", commentUser, comment.Content)
		}
	}
	// 题目3：钩子函数
	// 演示钩子函数效果
	Task3.DemonstrateHooks(Task3.PostgresDb)

	// 演示文章钩子函数
	Task3.DemonstratePostHooks(Task3.PostgresDb)

	fmt.Println("\n=== 钩子函数演示完成 ===")
}
