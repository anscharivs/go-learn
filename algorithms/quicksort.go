package algorithms

// Uppercase to be "public"
func Quicksort(arr []int, low int, high int) {

	// Built-in function "len"
	if len(arr) <= 1 {
		return
	}

	if low < high {
		part := partition(arr, low, high)
		// Recursive call
		Quicksort(arr, low, part-1)
		Quicksort(arr, part+1, high)
	}
}

func partition(arr []int, low int, high int) int {

	pivot := arr[high]

	i := low - 1

	for j := low; j < high; j++ {
		if arr[j] <= pivot {
			i++
			// Swap syntax
			arr[i], arr[j] = arr[j], arr[i]
		}
	}

	arr[i+1], arr[high] = arr[high], arr[i+1]

	return i + 1
}
