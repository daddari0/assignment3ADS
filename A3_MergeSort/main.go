package main

import "fmt"

func mergeSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}
	mid := len(arr) / 2
	left := mergeSort(append([]int{}, arr[:mid]...))
	right := mergeSort(append([]int{}, arr[mid:]...))
	return merge(left, right)
}

func merge(left, right []int) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}
	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

func main() {
	fmt.Println("========== A3: Merge Sort ===========")
	fmt.Println("Scenario: Merging huge logs from two different servers into one chronological file.")
	fmt.Println()

	arr := []int{98, 83, 50, 62, 47, 89, 59, 26, 94, 35}
	fmt.Println("Original array:", arr)

	leftHalf := []int{47, 50, 62, 83, 98} 
	rightHalf := []int{26, 35, 59, 89, 94}
	fmt.Println()
	fmt.Println("--- Final Merge Step ---")
	fmt.Println("Left sorted half: ", leftHalf)
	fmt.Println("Right sorted half:", rightHalf)
	merged := merge(leftHalf, rightHalf)
	fmt.Println("Merged result:    ", merged)

	arr2 := []int{98, 83, 50, 62, 47, 89, 59, 26, 94, 35}
	sorted := mergeSort(arr2)
	fmt.Println("Fully sorted array:", sorted)
}
