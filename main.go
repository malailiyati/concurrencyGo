package main

import (
	"fmt"
	"sync"

	"github.com/malailiyati/concurrencyGo/concurrency"
)

func main() {
	//no1
	var wg sync.WaitGroup

	name := "Andi"

	fmt.Printf("%s memulai rutinitas pagi \n", name)

	wg.Add(1)
	go concurrency.Mandi(name, &wg)
	wg.Wait()

	wg.Add(1)
	go concurrency.BuatKopi(name, &wg)
	wg.Wait()

	wg.Add(1)
	go concurrency.Sarapan(name, &wg)
	wg.Wait()

	fmt.Printf("%s berangkat bekerja", name)

	//no 2
	messages := make(chan concurrency.Text)
	// var wg sync.WaitGroup
	wg.Add(1)
	go concurrency.Board(messages, &wg)
	concurrency.SendMessage(messages, "Andi", "Aku pulang telat")
	concurrency.SendMessage(messages, "Ayu", "Jangan lupa angkat pakaian kalau hujan")
	concurrency.SendMessage(messages, "Ibu", "Jangan lupa makan siang")

	close(messages)
	wg.Wait()

	//no 3
	// var wg sync.WaitGroup
	var mtx sync.Mutex

	names := []string{"Andi", "Budi", "Agus", "Bima"}

	for _, name := range names {
		wg.Add(1)
		go concurrency.Person(name, &mtx, &wg)
	}

	wg.Wait()
	fmt.Println("Microwave tidak ada yang menggunakan")

}
