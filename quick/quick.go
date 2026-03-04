package quick

func SortInts(arr []int) {
	quicksort(arr, 0, len(arr)-1)
}

func quicksort(arr []int, low, high int) {
	if low < high {
		p := partition(arr, low, high)
		quicksort(arr, low, p-1)
		quicksort(arr, p+1, high)
	}
}

func partition(arr []int, low, high int) int {
	pivot := arr[high]
	swap_index := low
	for j := low; j <= high; j++ {
		if arr[j] < pivot {
			swap(arr, j, swap_index)
			swap_index += 1
		}
	}
	swap(arr, swap_index, high)
	return swap_index
}

func swap(arr []int, a, b int) {
	temp := arr[a]
	arr[a] = arr[b]
	arr[b] = temp
}
