package main

import "fmt"

func main( ) {
	bubbleSort([]int{5,4,3,2,1})
}






func bubbleSort(arr []int){ 
	

	for j := 0; j < len(arr)-1; j ++ {
		for i := 0; i < len(arr)-1; i ++ {
		fmt.Println(arr[i], arr[i+1])
		if arr[i] > arr[i+1] { 
			arr[i], arr[i+1] = arr[i+1], arr[i]
		}
	}
	
	}

	
	
	fmt.Println(arr)
}