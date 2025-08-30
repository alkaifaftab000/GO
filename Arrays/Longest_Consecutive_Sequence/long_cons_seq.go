package longest_consecutive_sequence

import (
	"fmt"
	"math"
	"slices"
)

func Brute(arr []int8, size int8) int8 {
	fmt.Println("Enter Brute")
	var longest int8 = 1

	for i := range size {
		var count int8 = 1
		var target = arr[i]
		for LinearSearch(arr, size, target+1) {
			target++
			count++
		}
		fmt.Println("from linear Count: ", count)
		if count > longest {
			longest = count
		}
	}
	fmt.Println("Exited Brute: ", longest)
	return longest
}

func LinearSearch(arr []int8, size int8, target int8) bool {
	fmt.Println("Enter Linear Search")
	for i := range size {
		if target == arr[i] {
			return true
		}
	}
	fmt.Println("Exited Linear Search")
	return false
}

/*
Better
1. Sort the Array
2. Ignore the Duplicate
3. if you find the next number, count++, update the smallest
4. if you do not find the next number, rest count and smallest
*/
func Better(arr []int8, size int8) int8 {
	fmt.Println("Entered Better")
	slices.Sort(arr)
	fmt.Println("Sorted Array: ", arr)

	var longest int8 = 1
	var lastSmaller int8 = math.MinInt8
	var cnt int8 = 0
	for i := range size {
		if arr[i]-1 == lastSmaller {
			cnt++
			lastSmaller = arr[i]
		} else if arr[i] != lastSmaller {
			cnt = 1
			lastSmaller = arr[i]
		}
		longest = max(longest, cnt)
	}

	fmt.Println("Exited Better")
	return longest
}
