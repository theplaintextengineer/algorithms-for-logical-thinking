package examples

import (
	"algorithms-for-logical-thinking/algorithms"
	"fmt"
)

func FindMissingExample() {
	arr := []int{10,12,11,13,15,16,17}

	e := algorithms.FindMissingInSortedArray(arr)

	fmt.Println("Missing Element: ", e)
}
