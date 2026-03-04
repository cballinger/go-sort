package selection

func SortInts(arr []int) {
	if len(arr) <= 1 {
		return
	}
	for index, val := range arr {
		smallest_val_index := index
		for j := index + 1; j < len(arr); j++ {
			if arr[j] < arr[smallest_val_index] {
				smallest_val_index = j
			}
		}
		arr[index] = arr[smallest_val_index]
		arr[smallest_val_index] = val
	}
}
