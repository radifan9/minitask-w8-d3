package routine

import (
	"fmt"
	"sync"
	"time"
)

func MorningRoutine() {
	defer fmt.Println("Berangkat kerja")
	var wg sync.WaitGroup

	// Shower
	wg.Add(1)
	go Shower(&wg)
	wg.Wait()

	// Make a coffee
	wg.Add(1)
	go MakeCoffee(&wg)
	wg.Wait()

	// Make a breakfast
	wg.Add(1)
	go MakeBreakfast(&wg)
	wg.Wait()

	// Make the bed
	wg.Add(1)
	go MakeBed(&wg)
	wg.Wait()

}

func Shower(wg *sync.WaitGroup) {
	defer wg.Done()
	defer fmt.Println("Selesai mandi")

	fmt.Println("Mulai mandi")
	time.Sleep(1 * time.Second)
}

func MakeCoffee(wg *sync.WaitGroup) {
	defer wg.Done()
	defer fmt.Println("Selesai buat kopi")

	fmt.Println("Mulai buat kopi")
	time.Sleep(1 * time.Second)
}

func MakeBreakfast(wg *sync.WaitGroup) {
	defer wg.Done()
	defer fmt.Println("Selesai buat sarapan")

	fmt.Println("Mulai buat sarapan")
	time.Sleep(1 * time.Second)
}

func MakeBed(wg *sync.WaitGroup) {
	defer wg.Done()
	defer fmt.Println("Selesai merapikan kasur")

	fmt.Println("Mulai merapikan kasur")
	time.Sleep(1 * time.Second)
}
