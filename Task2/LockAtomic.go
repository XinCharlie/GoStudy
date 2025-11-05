package Task2

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// 使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// 考察点 ：原子操作、并发数据安全。
func IncrementAtomic() int64 {
	var valueCounter int64
	var wg sync.WaitGroup
	wg.Add(10)
	for range 10 {
		go func() {
			defer wg.Done()
			for range 1000 {
				atomic.AddInt64(&valueCounter, 1)
			}
		}()
	}
	wg.Wait()
	fmt.Printf("Atomic increment result: %v\n", atomic.LoadInt64(&valueCounter))
	return atomic.LoadInt64(&valueCounter)
}
