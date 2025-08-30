package main

import (
	"Arrays/Helper"
	a "Arrays/Longest_Consecutive_Sequence"
	"fmt"
)

func main() {
	arr, size := Helper.InputzSlice()
	fmt.Println("Final Answer: ", a.Brute(arr, size))
	fmt.Println("Final Better Answer: ", a.Brute(arr, size))
}
