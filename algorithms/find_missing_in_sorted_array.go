package algorithms

func FindMissingInSortedArray(arr []int) int {
	if len(arr) == 0 {
		return -1
	}

	diff := arr[0] - 0 // d = T(0) - nk ; n = 0 => d = T(0)
	s, e := 0, len(arr)-1

	for s < e {
		mid := s + (e-s)/2
		if arr[mid]-mid == diff { // Problem on RIGHT SIDE
			s = mid + 1
		} else { // Problem on LEFT SIDE
			e = mid - 1
		}
	}

	return s + diff
}
