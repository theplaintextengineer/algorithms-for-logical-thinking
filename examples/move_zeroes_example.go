package examples

import (
	"algorithms-for-logical-thinking/algorithms"
	"fmt"
)

func MoveZerosExample() {
	arr := []int{0, 1, 3, 12, 0, 0, 15}
	fmt.Println(algorithms.MoveZeros(arr))
}
