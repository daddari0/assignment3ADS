package main

import "fmt"

func binarySearch(arr []int, target int) int {
	low, high := 0, len(arr)-1
	step := 1

	fmt.Printf("Searching for %d in sorted array: %v\n", target, arr)
	fmt.Println()
	for low <= high {
		mid := (low + high) / 2
		fmt.Printf("Step %d: Low=%d, High=%d, Mid=%d, arr[Mid]=%d\n", step, low, high, mid, arr[mid])

		if arr[mid] == target {
			fmt.Printf("  -> arr[%d] == %d, FOUND!\n", mid, target)
			return mid
		} else if arr[mid] < target {
			fmt.Printf("  -> arr[%d]=%d < %d, search RIGHT half\n", mid, arr[mid], target)
			low = mid + 1
		} else {
			fmt.Printf("  -> arr[%d]=%d > %d, search LEFT half\n", mid, arr[mid], target)
			high = mid - 1
		}
		step++
	}
	fmt.Println("  -> NOT FOUND")
	return -1
}

func main() {
	fmt.Println("========== B1: Binary Search ==========")
	fmt.Println("Scenario: Locating a user ID in a sorted database of 1 million registered users.")
	fmt.Println()

	sorted := []int{26, 35, 47, 50, 59, 62, 83, 89, 94, 98}
	target := 47
	fmt.Printf("Sorted dataset: %v\n", sorted)
	fmt.Printf("Target (T2): %d\n\n", target)

	idx := binarySearch(sorted, target)
	fmt.Printf("\nResult: found at index %d\n", idx)
}
