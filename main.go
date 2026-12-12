package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size <= 0 {
		return []int{}
	}
	slc := make([]int, size)
	for i := 0; i < size; i++ {
		slc[i] = rand.Int()
	}
	return slc

}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	maxNumber := data[0]
	for _, v := range data {
		if v > maxNumber {
			maxNumber = v
		}
	}
	return maxNumber
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	if len(data) < CHUNKS {
		return maximum(data)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	slcOfMax := make([]int, 0, CHUNKS)
	wg.Add(CHUNKS)
	lenOfPart := len(data) / CHUNKS
	for i := 0; i < CHUNKS; i++ {
		firstIndex := i * lenOfPart
		lastIndex := firstIndex + lenOfPart
		if i == CHUNKS-1 {
			lastIndex = len(data)
		}
		go func() {
			defer wg.Done()
			maxNumber := maximum(data[firstIndex:lastIndex])
			mu.Lock()
			defer mu.Unlock()
			slcOfMax = append(slcOfMax, maxNumber)
		}()
	}
	wg.Wait()
	return maximum(slcOfMax)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())
}
