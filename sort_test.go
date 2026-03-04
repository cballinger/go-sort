package gosort

import (
	"math/rand"
	"sort"
	"testing"

	"github.com/cballinger/go-sort/bubble"
	"github.com/cballinger/go-sort/insertion"
	"github.com/cballinger/go-sort/merge"
	"github.com/cballinger/go-sort/quick"
	"github.com/cballinger/go-sort/selection"
)

func generateRandomSlice(size int) []int {
	slice := make([]int, size)
	for i := 0; i < size; i++ {
		slice[i] = rand.Intn(10000)
	}
	return slice
}

func BenchmarkSelectionSort(b *testing.B) {
	data := generateRandomSlice(10000)
	b.ResetTimer()
	for b.Loop() {
		temp := make([]int, len(data))
		copy(temp, data)
		selection.SortInts(temp)
	}
}

func BenchmarkInsertionSort(b *testing.B) {
	data := generateRandomSlice(10000)
	b.ResetTimer()
	for b.Loop() {
		temp := make([]int, len(data))
		copy(temp, data)
		insertion.SortInts(temp)
	}
}

func BenchmarkBubbleSort(b *testing.B) {
	data := generateRandomSlice(10000)
	b.ResetTimer()
	for b.Loop() {
		temp := make([]int, len(data))
		copy(temp, data)
		bubble.SortInts(temp)
	}
}

func BenchmarkMergeSort(b *testing.B) {
	data := generateRandomSlice(10000)
	b.ResetTimer()
	for b.Loop() {
		temp := make([]int, len(data))
		copy(temp, data)
		merge.SortInts(temp)
	}
}

func BenchmarkQuickSort(b *testing.B) {
	data := generateRandomSlice(10000)
	b.ResetTimer()
	for b.Loop() {
		temp := make([]int, len(data))
		copy(temp, data)
		quick.SortInts(temp)
	}
}

func BenchmarkGoSort(b *testing.B) {
	data := generateRandomSlice(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		temp := make([]int, len(data))
		copy(temp, data)
		sort.Ints(temp)
	}
}
