package LRU

import (
	"fmt"
	"sync"
)

func test() {
	cache, _ := CreateLRUcache[int, int](10)

	var wg sync.WaitGroup
	numWorkers := 10000

	wg.Add(numWorkers)
	for i := 0; i < numWorkers; i++ {
		go func(i int) {
			defer wg.Done()
			cache.Put(i, i)

		}(i)
	}
	wg.Wait()

	wg.Add(numWorkers)
	for i := 0; i < numWorkers; i++ {
		go func(i int) {
			defer wg.Done()
			cache.Get(i)
		}(i)
	}
	wg.Wait()

	fmt.Printf("最终缓存长度: %d\n", cache.len)
	val, ok := cache.Get(0)
	fmt.Printf("Get(0) 结果: value=%v, ok=%v\n", val, ok)
}

func main() {
	test()
}
