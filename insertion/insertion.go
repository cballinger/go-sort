package insertion

func SortInts(arr []int) {
	for i := 1; i < len(arr); i++ {
		// Get the lowest index that's greater than i
		lowest_position := i
		for j := i - 1; j >= 0; j-- {
			if arr[i] < arr[j] {
				lowest_position = j
			}
		}
		// i should be moved to lowest_position and others shuffled up
		next := arr[i]
		for k := lowest_position; k <= i; k++ {
			temp := next
			next = arr[k]
			arr[k] = temp
		}
	}
}
