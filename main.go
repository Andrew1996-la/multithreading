package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	numbers := make([]int, size)

	for i := 0; i < size; i++ {
		numbers[i] = 1 + rand.IntN(1_000_000)
	}

	return numbers
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]

	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	var wg sync.WaitGroup
	maxValues := make([]int, CHUNKS)
	chunkSize := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			start := i * chunkSize
			end := start + chunkSize

			// последний чанк забирает остаток
			if i == CHUNKS-1 {
				end = len(data)
			}

			max := data[start]

			for j := start + 1; j < end; j++ {
				if data[j] > max {
					max = data[j]
				}
			}

			maxValues[i] = max
		}(i)
	}

	wg.Wait()

	finalMax := maxValues[0]
	for i := 1; i < len(maxValues); i++ {
		if maxValues[i] > finalMax {
			finalMax = maxValues[i]
		}
	}

	return finalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	numbers := generateRandomElements(SIZE)
	fmt.Println(numbers)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(numbers)
	elapsed := time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start = time.Now()
	max = maxChunks(numbers)
	elapsed = time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
