package Task2

import (
	"fmt"
	"sync"
)

// 编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
// 考察点 ：通道的基本使用、协程间通信。
func GoroutineChan() {
	ch := make(chan int)
	var wg sync.WaitGroup

	// 启动生产者和消费者
	wg.Add(2)
	go producer(ch, &wg)
	go consumer(ch, &wg)

	wg.Wait()
}

func producer(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(ch)
	for i := 1; i <= 10; i++ {
		fmt.Printf("Send value %v \n", i)
		ch <- i
	}

	fmt.Println("生产者完成数据生成")
}

func consumer(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		data, ok := <-ch
		if !ok {
			fmt.Println("消费者: 通道已关闭，没有更多数据")
			break
		}

		fmt.Printf("Received value %v \n", data)
	}

	fmt.Println("消费者完成数据处理")
}
