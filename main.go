package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE      = 100_000_000
	CHUNKS    = 8
	MAX_VALUE = SIZE
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size == 0 {
		return nil
	}
	result := make([]int, size)
	for i := 0; i < size; i++ {
		// Используем +1 так как Intn(n) возвращает [0, n)
		result[i] = rand.Intn(MAX_VALUE) + 1
	}
	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	result := data[0]
	for _, value := range data {
		if value > result {
			result = value
		}
	}
	return result
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	// Если данных меньше чем чанков, используем обычный поиск
	if len(data) < CHUNKS {
		return maximum(data)
	}

	var wg sync.WaitGroup
	maxs := make([]int, CHUNKS)
	chunkSize := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		start := i * chunkSize
		end := start + chunkSize

		// Если это последний чанк, он должен забрать все оставшиеся элементы
		if i == CHUNKS-1 {
			end = len(data)
		}

		go func(s, e int) {
			defer wg.Done()
			maxs[i] = maximum(data[s:e])
		}(start, end)
	}
	wg.Wait()
	return maximum(maxs)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", max, elapsed.Microseconds())
}
