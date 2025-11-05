package Task2

import (
	"fmt"
	"sync"
)

// 编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// 考察点 ： sync.Mutex 的使用、并发数据安全。
func Increment() int64 {
	var wg sync.WaitGroup
	wg.Add(10)
	var mutex sync.Mutex
	var sharedNumber int64 = 0
	for range 10 {
		go func() {
			defer wg.Done()
			for range 1000 {
				mutex.Lock()
				sharedNumber++
				mutex.Unlock()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("Increment result: %v\n", sharedNumber)
	return sharedNumber
}
