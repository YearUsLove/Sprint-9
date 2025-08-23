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
	if size <= 0 { // ваш код здесь
		return []int{}
	}

	slice := make([]int, size)

	for i := range slice {
		slice[i] = rand.Int()
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 { // ваш код здесь
		return 0
	}

	maxLvl := data[0]

	for _, ch := range data {
		if ch > maxLvl {
			maxLvl = ch
		}

	}
	return maxLvl
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	length := len(data) // ваш код здесь
	if length == 0 {
		return 0
	}

	numChunks := CHUNKS
	if length < CHUNKS {
		numChunks = length
	}

	chunksSize := length / numChunks
	if chunksSize == 0 {
		chunksSize = 1
	}
	maxValues := make([]int, numChunks)
	var wg sync.WaitGroup

	wg.Add(numChunks)

	for i := 0; i < numChunks; i++ {
		start := i * chunksSize
		end := start + chunksSize
		if i == numChunks-1 || end > length {
			end = length
		}
		chunk := data[start:end]

		go func(idx int, chunk []int) {
			defer wg.Done()
			maxValues[idx] = maximum(chunk)
		}(i, chunk)

	}

	wg.Wait()

	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE) // ваш код здесь

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now() // ваш код здесь
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start = time.Now() // ваш код здесь
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
