package Rearrange_Alternating_Positive_Negative

import "fmt"

//Brtue Force
// Two Pass
// Two Additonal Array half size
func Brute(arr []int8, size int8) []int8 {
	var half_size int8 = size / 2
	var pos []int8
	var neg []int8

	for i := range size {
		if arr[i] > 0 {
			pos = append(pos, arr[i])
		} else {
			neg = append(neg, arr[i])
		}
	}

	for i := range half_size {
		arr[2*i] = pos[i]
		arr[2*i+1] = neg[i]
	}
	return arr
}

//Better
// One Array Same size
// One Pass
func Better(arr []int8, size int8) []int8 {
	var ans []int8
	var posIndex int8 = 0
	var negIndex int8 = 1
	for i := range size {
		if arr[i] > 0 {
			ans = append(ans, arr[posIndex])
			posIndex += 2
		} else {
			ans = append(ans, arr[negIndex])
			negIndex += 2
		}
	}
	return ans
}

// Another Type
// Not Equal Positive and Negative

func NotEqualPosNeg(arr []int8, size int8) []int8 {
	var pos []int8
	var neg []int8

	for i := range size {
		if arr[i] > 0 {
			pos = append(pos, arr[i])
		} else {
			neg = append(neg, arr[i])
		}
	}

	fmt.Println("Pos Array: ", pos)
	fmt.Println("Neg Array: ", neg)

	var negLen int8 = int8(len(neg))
	var posLen int8 = int8(len(pos))
	if posLen > negLen {
		for i := range negLen {
			arr[2*i] = pos[i]
			arr[2*i+1] = neg[i]
		}
		fmt.Println("Pos> Len Done")
		var i int8 = negLen + 1
		for i < posLen {
			arr[i] = pos[i]
			i++
		}
		fmt.Println("Pos Left")
	} else {
		for i := range posLen {
			arr[2*i] = pos[i]
			arr[2*i+1] = neg[i]
		}
		var i int8 = posLen + 1
		for i < negLen {
			arr[i] = neg[i]
			i++
		}
	}
	return arr
}
