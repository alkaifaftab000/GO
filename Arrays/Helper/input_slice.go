package Helper

import "fmt"

func InputzSlice() ([]int8, int8) {
	var size int8 = 0
	fmt.Print("Enter Slice Size: ")
	fmt.Scan(&size)
	fmt.Println("Array Size", size)

	arr := make([]int8, size)
	for i := range size {
		var num int8 = 0
		fmt.Printf("Enter %d Element: ", i+1)
		fmt.Scan(&num)
		fmt.Println("")
		arr[i] = num
	}
	fmt.Println("Array:", arr)
	return arr, size

}
