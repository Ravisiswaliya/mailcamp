package main

import (
	"fmt"
	"sync"
)

type Recipient struct {
	Email string
	Name  string
}

func main() {
	fmt.Println("Sending Emails Concurrently ...")
	var wg sync.WaitGroup

	mailChan := make(chan Recipient)

	go func() {
		loadRecipients("./emails.csv", mailChan)
	}()

	workerCount := 5
	wg.Add(workerCount)
	for i := 1; i <= workerCount; i++ {
		// defer wg.Done()
		// wg.Add(1)
		go emailWorker(i, mailChan, &wg)
	}

	wg.Wait()

	fmt.Println("All emails have been dispatched.")
}
