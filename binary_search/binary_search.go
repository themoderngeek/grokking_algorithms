package main

import (
	"fmt"
	"math"
)

func main() {
	numbers := make([]int, 0, 1000)

	for i := 0; i < 1000; i++ {
		numbers = append(numbers, i)
	}

	fmt.Println(binary_search(numbers, 999))  // 999
	fmt.Println(binary_search(numbers, 9999)) // -1
}

func binary_search(arr []int, item int) (index int) {
	low := 0
	high := len(arr) - 1

	for low <= high {
		mid := int(math.Floor(float64(low) + float64(high)/2))
		guess := arr[mid]
		if guess == item {
			return mid
		} else if guess > item {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return -1
}
