package selection

import (
	"math/rand"
	"slices"
	"testing"
)

func TestSortIntsEmptyArrayReturnsEmpty(t *testing.T) {
	test_arr := []int{}
	SortInts(test_arr)
	if !slices.Equal(test_arr, []int{}) {
		t.Errorf("Expected empty array, but got: %v", test_arr)
	}

}
func TestSortIntsCorrectlySorts(t *testing.T) {
	test_arr := generateRandomSlice(10000)
	SortInts(test_arr)
	if !slices.IsSorted(test_arr) {
		t.Errorf("Not sorted: %v", test_arr)
	}
}

func generateRandomSlice(size int) []int {
	slice := make([]int, size)
	for i := 0; i < size; i++ {
		slice[i] = rand.Intn(1000000)
	}
	return slice
}
