package algorithms

func MoveZeros(arr []int) []int {
	for i, zb := 0, -1; i < len(arr); i++ {
		if arr[i] == 0 {
			zb++                              // Increase Zero Boundary
			arr[i], arr[zb] = arr[zb], arr[i] // Swap the elements - Go Way!
		}
	}

	return arr
}
