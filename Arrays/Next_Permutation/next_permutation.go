package nextpermutation

import (
	"fmt"
	"slices"
)

/* 3 key observation
1. Find the break point - [from end if any case- index = (arr[i+1]<arr[i]) - break]
2. swap break point - with closest smallest element
3. sort the element from break and add
---
edge case
if array already in last permutation
1. then there is no break point
2. if no break point - revers and retunrn

*/

func Optimal(arr []int8, size int8) []int8 {
	fmt.Println("Entered Optimal")
	var breakPoint int8 = FindBreakPoint(arr, size)
	if breakPoint == -1 {
		slices.Reverse(arr)
		return arr
	}
	FindClosestSmallest(arr, breakPoint, size)
	SortBreakPoint(arr, breakPoint, size)

	fmt.Println("Exited Optimal")
	return arr
}

// break point
func FindBreakPoint(arr []int8, size int8) int8 {
	fmt.Println("Entered FindBreakPoint")
	var index int8 = -1
	for i := size - 2; i >= 0; i-- {
		if arr[i] < arr[i+1] {
			index = arr[i]
			break
		}
	}

	fmt.Println("Break Point: ", index)

	fmt.Println("Exited FindBreakPoint")
	return index
}

// keep in mind - we have break point means from last till break we are satisfying arr[i]<arr[i+1]
// to get valid swap - we must re iterate from end and till break and check the same
func FindClosestSmallest(arr []int8, breakPoint int8, size int8) {
	fmt.Println("Entered Find Closest Smallest")
	for i := size - 1; i >= breakPoint; i-- {
		if arr[i] > arr[breakPoint] {
			arr[i], arr[breakPoint] = arr[breakPoint], arr[i]
			break
		}
	}
	fmt.Println("Array: ", arr)
	fmt.Println("Exited Find Closest Smallest")
}

// sort the array from breakpoint +1
// put it back
func SortBreakPoint(arr []int8, breakPoint int8, size int8) {
	fmt.Println("Entered Sort Break Point")
	start := breakPoint + 1

	if start >= size {
		return
	}

	sub := make([]int8, size-start)
	copy(sub, arr[start:])

	slices.Sort(sub)

	copy(arr[start:], sub)
	fmt.Println("Exited Sort Break Point")
}
