package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/radifan9/minitask-w8-d3/internal/board"
	"github.com/radifan9/minitask-w8-d3/internal/models"
	"github.com/radifan9/minitask-w8-d3/internal/use"
)

func main() {
	fmt.Println("--- --- Minitask W8 D3 --- ---")

	// --- --- No 1 --- ---
	// routine.MorningRoutine()

	// --- --- No 2 --- ---
	msg1 := models.NewBoardMessage("Ce", "Titip mie")
	msg2 := models.NewBoardMessage("Siddiq", "Bangunin pagi")
	msg3 := models.NewBoardMessage("Feb", "Titip padang")
	msg4 := models.NewBoardMessage("Federus", "Beliin mie aceh")

	// Store messages
	messages := []models.BoardMessage{msg1, msg2, msg3, msg4}

	// Unbuffered channel for one-by-one print
	messagesToRead := make(chan models.BoardMessage)

	// Reader
	go board.Reader(messagesToRead)

	// Process each message sequentially
	for _, v := range messages {
		messagesToRead <- v

		// Add delay
		time.Sleep(1500 * time.Millisecond)
	}

	// Close the channel
	close(messagesToRead)

	// --- --- No 3 --- ---
	var wg sync.WaitGroup
	var mu sync.Mutex

	fmt.Println("\nOpet menggunakan microwave")
	wg.Add(1)
	use.UseMicrowave(&wg, &mu, true)
	wg.Wait()

	wg.Add(1)
	use.UseMicrowave(&wg, &mu, false)
	wg.Wait()

	fmt.Println("\nCe menggunakan microwave")
	wg.Add(1)
	use.UseMicrowave(&wg, &mu, true)
	wg.Wait()

	wg.Add(1)
	use.UseMicrowave(&wg, &mu, false)
	wg.Wait()
}
