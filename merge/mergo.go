package merge

func SortInts(arr []int) {
	sorted := mergeSort(arr)
	copy(arr, sorted)
}

func merge(left, right []int) []int {
	final := []int{}
	i := 0
	j := 0
	for i < len(left) && j < len(right) {
		if left[i] < right[j] {
			final = append(final, left[i])
			i++
		} else {
			final = append(final, right[j])
			j++
		}
	}
	for i < len(left) {
		final = append(final, left[i])
		i++
	}
	for j < len(right) {
		final = append(final, right[j])
		j++
	}
	return final
}

func mergeSort(arr []int) []int {
	if len(arr) < 2 {
		return arr
	}

	mid := len(arr) / 2
	left := arr[:mid]
	right := arr[mid:]
	sorted_left := mergeSort(left)
	sorted_right := mergeSort(right)
	return merge(sorted_left, sorted_right)
}
