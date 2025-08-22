package use

import (
	"sync"
)

func UseMicrowave(wg *sync.WaitGroup, mu *sync.Mutex, isUse bool) {
	defer wg.Done()
	mu.Lock()
	if isUse {
		println("Microwave is used")
	} else {
		println("Microwave is done used")
	}
	mu.Unlock()
}
