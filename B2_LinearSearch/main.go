package main

import "fmt"

func linearSearch(arr []int, target int) int {
	comparisons := 0

	fmt.Printf("Searching for %d in: %v\n\n", target, arr)
	for i, v := range arr {
		comparisons++
		fmt.Printf("Step %d: arr[%d]=%d ", comparisons, i, v)
		if v == target {
			fmt.Printf("== %d -> FOUND!\n", target)
			fmt.Printf("\nTotal comparisons: %d\n", comparisons)
			return i
		}
		fmt.Printf("!= %d -> continue\n", target)
	}
	fmt.Printf("\nTotal comparisons: %d (not found)\n", comparisons)
	return -1
}

func main() {
	fmt.Println("========== B2: Linear Search ==========")
	fmt.Println("Scenario: Finding a specific file in an unsorted directory of 1,000 items.")
	fmt.Println()

	arr := []int{98, 83, 50, 62, 47, 89, 59, 26, 94, 35}
	target := 83
	fmt.Printf("Dataset: %v\n", arr)
	fmt.Printf("Target (T1): %d\n\n", target)

	idx := linearSearch(arr, target)
	fmt.Printf("Result: found at index %d\n", idx)
	fmt.Println("Average-case time complexity: O(N)")
}
