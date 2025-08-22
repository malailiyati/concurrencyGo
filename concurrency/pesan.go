package concurrency

import (
	"fmt"
	"sync"
)

type Text struct {
	NamaPengirim string
	IsiPesan     string
}

func SendMessage(ch chan<- Text, name, message string) {
	ch <- Text{
		NamaPengirim: name,
		IsiPesan:     message,
	}
}

func Board(ch <-chan Text, wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range ch {
		fmt.Printf("Pesan dari %s : %s\n", msg.NamaPengirim, msg.IsiPesan)
	}
}
