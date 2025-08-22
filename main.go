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
		slice[i] = rand.Intn(1_000_000) + 1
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

	chunksSize := length / CHUNKS
	if chunksSize == 0 {
		chunksSize = 1
	}
	maxValues := make([]int, CHUNKS)
	var wg sync.WaitGroup

	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * chunksSize
		end := start + chunksSize
		if i == CHUNKS-1 || end > length {
			end = length
		}

		go func(idx, s, e int) {
			defer wg.Done()
			if s >= length {
				maxValues[idx] = 0
				return
			}

			maxVal := data[s]
			for _, v := range data[s+1 : e] {
				if v > maxVal {
					maxVal = v
				}
			}
			maxValues[idx] = maxVal
		}(i, start, end)
	}

	wg.Wait()

	maxVal := maxValues[0]
	for _, v := range maxValues[1:] {
		if v > maxVal {
			maxVal = v
		}
	}

	return maxVal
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
