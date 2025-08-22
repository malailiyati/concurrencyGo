package concurrency

import (
	"fmt"
	"sync"
	"time"
)

func Mandi(name string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("%s memulai mandi \n", name)
	time.Sleep(1 * time.Second)
	fmt.Printf("%s selesai mandi \n", name)
}

func BuatKopi(name string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("%s mulai membuat kopi \n", name)
	time.Sleep(1 * time.Second)
	fmt.Printf("%s selesai membuat kopi \n", name)
}

func Sarapan(name string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("%s mulai sarapan \n", name)
	time.Sleep(1 * time.Second)
	fmt.Printf("%s selesai sarapan \n", name)
}
