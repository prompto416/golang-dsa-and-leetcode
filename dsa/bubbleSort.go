package main

import "fmt"

func main( ) {
	bubbleSort([]int{64, 34, 25, 12, 22, 11, 90, 5})
}






func bubbleSort(arr []int){ 
	

	for j := 0; j < len(arr)-1; j ++ {
		for i := 0; i < len(arr)-1-j; i ++ {
		fmt.Println(arr[i], arr[i+1])
		if arr[i] > arr[i+1] { 
			arr[i], arr[i+1] = arr[i+1], arr[i]
		}
	}
	
	}

	
	
	fmt.Println(arr)
}