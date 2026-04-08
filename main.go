package main

import (
	"log"
)

func main() {
	collection_1 := []int{3, 2, 1}     // max to min
	collection_2 := []int{4, 5, 8, 10} // min to max
	collection_3 := []int{6, 7, 9}     // min to max

	merged := merge(collection_1, collection_2, collection_3)

	log.Println("merged:", merged)

}

func merge(collection_1 []int, collection_2 []int, collection_3 []int) []int {
	sorted_1 := sortSlice(collection_1)
	sorted_2 := sortSlice(collection_2)
	sorted_3 := sortSlice(collection_3)

	merged_1 := mergeSorted(sorted_1, sorted_2)
	sorted_2 = mergeSorted(merged_1, sorted_3)
	return sorted_2
}

func sortSlice(slice []int) []int {
	if len(slice) <= 1 {
		return slice
	}
	return mergeSorted(sortSlice(slice[:len(slice)/2]), sortSlice(slice[len(slice)/2:]))
}

func mergeSorted(left, right []int) []int {
	result := make([]int, 0, len(left)+len(right))

	for len(left) > 0 && len(right) > 0 {
		if left[0] <= right[0] {
			result = append(result, left[0])
			left = left[1:]
		} else {
			result = append(result, right[0])
			right = right[1:]
		}
	}

	result = append(result, left...)
	result = append(result, right...)
	return result
}
