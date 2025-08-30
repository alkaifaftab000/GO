package leader_array

import "math"

func Brute(arr []int8, size int8) []int8 {
	var ans []int8
	var flag bool = true
	for i := range size {
		flag = true
		for j := i + 1; j < size; j++ {
			if arr[i] < arr[j] {
				flag = false
				break
			}
		}
		if flag {
			ans = append(ans, arr[i])
		}
	}
	return ans
}

func Optimal(arr []int8, size int8) []int8 {
	var ans []int8
	var eachLeader int8 = math.MinInt8
	for i := size - 1; i >= 0; i-- {
		if arr[i] > eachLeader {
			eachLeader = arr[i]
			ans = append(ans, eachLeader)
		}
	}
	return ans
}
