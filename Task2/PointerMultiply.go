package Task2

// 实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2
func Multiply(input *[]int) *[]int {
	for i := 0; i < len(*input); i++ {
		(*input)[i] = (*input)[i] * 2
	}
	return input
}
