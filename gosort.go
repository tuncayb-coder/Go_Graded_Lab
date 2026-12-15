// Tunjay Bayramzade 251ADB234
// Resources used: ChatGPT (OpenAI).
// AI (ChatGPT): Prompt summary: requested help implementing
// and checking balanced chunk splitting.
// Conversation: https://chatgpt.com/c/6b205e3d-5bb0-83eb-808a-70002d6bc056
// I watched youtube video and that helped me a lot: https://www.youtube.com/watch?v=V-lI7AmusGs
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Tunjay"
	StudentSurname = "Bayramzade"
	StudentID      = "251ADB234"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// AI (ChatGPT): Used for guidance implementing and checking ChunkCount
// Link: https://chatgpt.com/c/6b205e3d-5bb0-83eb-808a-70002d6bc056

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}

	count := int(math.Ceil(math.Sqrt(float64(n))))

	if count < 4 {
		return 4
	}

	return count
}

// AI (ChatGPT): Used for guidance implementing and checking SplitChunks
// Link: https://chatgpt.com/c/6b205e3d-5bb0-83eb-808a-70002d6bc056

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		return nil
	}

	chunks := make([][]int, k)
	baseSize := len(nums) / k
	remainder := len(nums) % k
	// I divide the numbers equally between chunks.
	// The remainder is distributed one element at a time
	// to the first chunks so that larger chunks come first.
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize
		if i < remainder {
			size++
		}

		end := start + size
		chunks[i] = make([]int, size)
		copy(chunks[i], nums[start:end])
		start = end
	}
	// I create separate slices and copy the values so sorting
	// the chunks does not change the original nums slice.

	return chunks
}

// AI (ChatGPT): Used for guidance implementing and checking MergeTwo
// Link: https://chatgpt.com/c/6b205e3d-5bb0-83eb-808a-70002d6bc056

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	// I use two indexes to track the next unused element
	// in each sorted slice and take the smaller one.

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// AI (ChatGPT): Used for guidance implementing and checking MergeAll
// Link: https://chatgpt.com/c/6b205e3d-5bb0-83eb-808a-70002d6bc056

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	result := make([]int, 0)
	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
	}
	return result
}

// AI (ChatGPT): Used for guidance implementing and checking SortChunks
// Link: https://chatgpt.com/c/6b205e3d-5bb0-83eb-808a-70002d6bc056

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	wg.Add(len(chunks))
	// I tell the WaitGroup how many goroutines must finish
	// before the function is allowed to return.
	for _, chunk := range chunks {
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	// I wait until every sorting goroutine has completed.
	wg.Wait()
}

// AI (ChatGPT): Used for guidance implementing and checking ConcurrentSort
// Link: https://chatgpt.com/c/6b205e3d-5bb0-83eb-808a-70002d6bc056

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI (ChatGPT): Used for guidance implementing and checking ParseNumbers
// Link: https://chatgpt.com/c/6b205e3d-5bb0-83eb-808a-70002d6bc056

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	numbers := make([]int, 0)

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		numbers = append(numbers, n)
	}

	return numbers, nil
}
