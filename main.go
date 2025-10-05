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

	if size <= 0 {
		return nil
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	nums := make([]int, size)
	for i := 0; i < size; i++ {
		nums[i] = r.Intn(SIZE)
	}
	return nums
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxVal := data[0]
	for _, num := range data[1:] {
		if num > maxVal {
			maxVal = num
		}
	}
	return maxVal
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var wg sync.WaitGroup
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	sliceChunk := len(data) / CHUNKS
	results := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * sliceChunk
		end := start + sliceChunk
		if i == CHUNKS-1 {
			end = len(data)
		}
		wg.Add(1)
		go func(idx int, part []int) {
			defer wg.Done()
			results[idx] = maximum(part)
		}(i, data[start:end])
	}
	wg.Wait()
	return maximum(results)

}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	slise := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(slise)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("\nМаксимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(slise)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

}
