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

// func NewText(name, text string) *Text {
// 	return &Text{
// 		NamaPengirim: name,
// 		IsiPesan:     text,
// 	}
// }

func Board(ch <-chan Text, wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range ch {
		fmt.Printf("Pesan dari %s : %s\n", msg.NamaPengirim, msg.IsiPesan)
	}
}
