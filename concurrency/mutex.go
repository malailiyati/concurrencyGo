package concurrency

import (
	"fmt"
	"sync"
)

func Person(name string, mtx *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()
	defer mtx.Unlock()
	mtx.Lock()
	fmt.Printf("%s menggunakan microwave\n", name)
	fmt.Printf("%s selesai menggunakan microwave\n", name)
}
