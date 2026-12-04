package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println("Case 1");
	rotate([]int{1, 2, 3, 4, 5, 6, 7}, 3)
	fmt.Println("Case 2");
	rotate([]int{-1, -100, 3, 99}, 2)
}


func rotate(nums []int, k int)  {
	k = k % len(nums);
	if k == 0 {
		return
	} else if len(nums) > 1 {
		slices.Reverse(nums);
		slices.Reverse(nums[0:k]);
		slices.Reverse(nums[k:len(nums)]);
	}
}