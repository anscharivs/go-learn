package main

import (
	"fmt"

	"github.com/anscharivs/go-learn/algorithms"
	//"github.com/anscharivs/go-learn/basics"
)

func main() {
	// basics.PrintBasics()

	arr := []int{5, 87, 44, 0, -55, 23, 74, 5}
	algorithms.Quicksort(arr, 0, len(arr)-1)
	fmt.Println(arr)
}
