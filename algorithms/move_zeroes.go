package algorithms

func MoveZeros(arr []int) []int {
	for i, zb := 0, -1; i < len(arr); i++ {
		if arr[i] == 0 {
			zb++                    // Increase Zero Boundary
			swap(&arr[i], &arr[zb]) // Swap the elements
		}
	}

	return arr
}

func swap(a *int, b *int) {
	c := *a // Value of a -> c
	*a = *b // Value of b -> Value of a
	*b = c  // c -> Value of b
}
