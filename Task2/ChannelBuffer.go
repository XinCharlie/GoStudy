package Task2

import (
	"fmt"
	"sync"
)

// 实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
// 考察点 ：通道的缓冲机制。
func GoroutineBuffer() {
	ch := make(chan int, 3)
	var wg sync.WaitGroup

	// 启动生产者和消费者
	wg.Add(2)
	go producerBuffer(ch, &wg)
	go consumerBuffer(ch, &wg)

	wg.Wait()
}

func producerBuffer(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(ch)
	for i := 1; i <= 10; i++ {
		fmt.Printf("带缓冲生产者发送: %d (当前通道长度: %d/%d)\n", i, len(ch), cap(ch))
		ch <- i
	}

	fmt.Println("生产者完成数据生成")
}

func consumerBuffer(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		data, ok := <-ch

		if !ok {
			fmt.Println("消费者: 通道已关闭，没有更多数据")
			break
		}
		fmt.Printf("带缓冲消费者接收: %d (当前通道长度: %d/%d)\n", data, len(ch), cap(ch))
	}

	fmt.Println("消费者完成数据处理")
}
