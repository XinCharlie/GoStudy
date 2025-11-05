package Task2

import (
	"fmt"
	"sync"
	"time"
)

func ScheduleGo(tasks *[]func(int) int) {
	var wg sync.WaitGroup
	wg.Add(len(*tasks))
	for i := range *tasks {
		task := func() {
			defer wg.Done()
			startTime := time.Now()
			if i == 1 {
				time.Sleep(1 * time.Second)
			} else {
				time.Sleep(2 * time.Second)
			}
			ret := (*tasks)[i](i + 1)
			elapsed := time.Since(startTime) // 计算耗时
			fmt.Printf("Task %v execution time is %v, result %v \n", i, elapsed, ret)
		}
		go task()
	}
	wg.Wait()
}
