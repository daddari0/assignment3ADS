package main

import "fmt"

func maxHeapify(arr []int, n, i int) {
	largest := i
	left := 2*i + 1
	right := 2*i + 2

	if left < n && arr[left] > arr[largest] {
		largest = left
	}
	if right < n && arr[right] > arr[largest] {
		largest = right
	}
	if largest != i {
		arr[i], arr[largest] = arr[largest], arr[i]
		maxHeapify(arr, n, largest)
	}
}

func buildMaxHeap(arr []int) {
	n := len(arr)
	for i := n/2 - 1; i >= 0; i-- {
		maxHeapify(arr, n, i)
	}
}

func extractMax(arr []int) (int, []int) {
	n := len(arr)
	max := arr[0]
	arr[0] = arr[n-1]
	arr = arr[:n-1]
	maxHeapify(arr, len(arr), 0)
	return max, arr
}

func heapSort(arr []int) {
	buildMaxHeap(arr)
	for i := len(arr) - 1; i > 0; i-- {
		arr[0], arr[i] = arr[i], arr[0]
		maxHeapify(arr, i, 0)
	}
}

func main() {
	fmt.Println("========== A1: Heap Sort ==========")
	fmt.Println("Scenario: Managing a CPU task scheduler where tasks have different priority levels.")
	fmt.Println()

	arr := []int{98, 83, 50, 62, 47, 89, 59, 26, 94, 35}
	fmt.Println("Original array:", arr)

	buildMaxHeap(arr)
	fmt.Println("After heapification (Max-Heap):", arr)

	max, remaining := extractMax(arr)
	fmt.Println("Extracted max:", max)
	fmt.Println("Array after extract-max:", remaining)

	arr2 := []int{98, 83, 50, 62, 47, 89, 59, 26, 94, 35}
	heapSort(arr2)
	fmt.Println("Fully sorted array:", arr2)
}
