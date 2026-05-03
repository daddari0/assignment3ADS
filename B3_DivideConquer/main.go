package main

import "fmt"

func findMinMax(arr []int, low, high int) (int, int) {
	if low == high {
		return arr[low], arr[low]
	}
	if high == low+1 {
		if arr[low] < arr[high] {
			return arr[low], arr[high]
		}
		return arr[high], arr[low]
	}

	mid := (low + high) / 2
	lMin, lMax := findMinMax(arr, low, mid)
	rMin, rMax := findMinMax(arr, mid+1, high)

	finalMin := lMin
	if rMin < finalMin {
		finalMin = rMin
	}
	finalMax := lMax
	if rMax > finalMax {
		finalMax = rMax
	}
	return finalMin, finalMax
}

func main() {
	fmt.Println("========== B3: Divide & Conquer (Min/Max) ==========")
	fmt.Println("Scenario: Finding both the Maximum and Minimum elements in a dataset simultaneously.")
	fmt.Println()

	arr := []int{98, 83, 50, 62, 47, 89, 59, 26, 94, 35}
	fmt.Println("Dataset:", arr)
	fmt.Println()

	min, max := findMinMax(arr, 0, len(arr)-1)
	fmt.Printf("Minimum: %d\n", min)
	fmt.Printf("Maximum: %d\n", max)
	fmt.Printf("Range (Max - Min): %d - %d = %d\n", max, min, max-min)
	fmt.Println()

	fmt.Println("--- Naive approach ---")
	naiveMin, naiveMax := arr[0], arr[0]
	comps := 0
	for _, v := range arr[1:] {
		if v < naiveMin {
			naiveMin = v
		}
		comps++
		if v > naiveMax {
			naiveMax = v
		}
		comps++
	}
	fmt.Printf("Naive comparisons: %d (always 2N-2 = %d)\n", comps, 2*len(arr)-2)
	fmt.Printf("D&C comparisons:   ~3N/2-2 = %d\n", 3*len(arr)/2-2)
	fmt.Println("D&C is more efficient by ~25%!")
}
