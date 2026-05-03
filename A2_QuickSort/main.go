package main

import "fmt"

func lomutoPartition(arr []int, low, high int) int {
	arr[low], arr[high] = arr[high], arr[low]
	pivot := arr[high]
	i := low - 1

	for j := low; j < high; j++ {
		if arr[j] <= pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}

func quickSort(arr []int, low, high int) {
	if low < high {
		pivot := lomutoPartition(arr, low, high)
		quickSort(arr, low, pivot-1)
		quickSort(arr, pivot+1, high)
	}
}

func main() {
	fmt.Println("========== A2: Quick Sort ==========")
	fmt.Println("Scenario: A high-frequency trading platform needs to sort stock prices in microseconds.")
	fmt.Println()

	arr := []int{98, 83, 50, 62, 47, 89, 59, 26, 94, 35}
	fmt.Println("Original array:", arr)
	fmt.Println("Pivot chosen: arr[0] =", arr[0])
	fmt.Println()

	fmt.Println("--- Lomuto Partition (first element as pivot) ---")
	arrCopy := make([]int, len(arr))
	copy(arrCopy, arr)
	pivotIdx := lomutoPartition(arrCopy, 0, len(arrCopy)-1)
	fmt.Println("After partition:", arrCopy)
	fmt.Printf("Pivot %d is now at index %d\n", arrCopy[pivotIdx], pivotIdx)
	fmt.Printf("Left side (<=pivot): %v\n", arrCopy[:pivotIdx])
	fmt.Printf("Right side (>pivot):  %v\n", arrCopy[pivotIdx+1:])
	fmt.Println()

	arr2 := []int{98, 83, 50, 62, 47, 89, 59, 26, 94, 35}
	quickSort(arr2, 0, len(arr2)-1)
	fmt.Println("Fully sorted array:", arr2)
}
