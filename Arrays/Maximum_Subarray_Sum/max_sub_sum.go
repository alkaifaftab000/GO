package Maximum_Subarray_Sum

import (
	"fmt"
	"math"
)

// func main() {
// 	var num int8 = 0
// 	fmt.Print("Enter the Array Size\n")
// 	fmt.Scan(&num)
// 	fmt.Printf("Array Size: %d \n", num)

// 	var arr []int8

// 	for range num {
// 		var a int8 = 0
// 		fmt.Scan(&a)
// 		arr = append(arr, a)
// 	}

// 	fmt.Println(arr)
// 	fmt.Println("Answer: ", MaxSubArraySum(arr, num))
// 	fmt.Println("Kadan Answer: ", KadansAlgo(arr, num))
// }

func MaxSubArraySum(arr []int8, size int8) int8 {
	var max int8 = math.MinInt8

	// var i int8 = 0
	for i := range size {
		var sum int8 = 0
		var j int8 = i
		for j = i; j < size; j++ {
			sum += arr[j]
			if sum > max {
				max = sum
			}

		}

	}

	return max
}

func KadansAlgo(arr []int8, size int8) int8 {
	var max int8 = math.MinInt8
	var sum int8 = 0
	var start int8 = 0
	var ansStart int8 = -1
	var ansEnd int8 = -1
	for i := range size {
		if sum == 0 {
			start = i
		}
		sum += arr[i]
		if max < sum {
			max = sum
			ansStart = start
			ansEnd = i
		}
		if sum < 0 {
			sum = 0
		}
	}
	fmt.Println("Sub Array Start: ", ansStart)
	fmt.Println("Sub Array End: ", ansEnd)
	return max

}
