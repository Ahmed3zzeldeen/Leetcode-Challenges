package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println("Case 1:")
	nums1 := []int{1, 2, 3, 0, 0, 0}
	m := 3
	nums2 := []int{2, 5, 6}
	n := 3

	fmt.Println(merge(nums1, m , nums2 , n))
}



func merge(nums1 []int, m int, nums2 []int, n int) []int {
    for i , num := range nums2 {
			nums1[i + m] = num;
    }
    slices.Sort(nums1)
    return nums1
}