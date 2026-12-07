package main

import (
	"fmt"
)

func main() {
	fmt.Println("Case 1");
	fmt.Println(canJump([]int{2, 3, 1, 1, 4}))
	fmt.Println("Case 2");
	fmt.Println(canJump([]int{3, 2, 1, 0, 4}))
}

func canJump(nums []int) bool {
  maxReach := 0;
	goalIndex := len(nums) - 1;
	if len(nums) == 1 {
		return true;
	}
	for indx, num := range nums {
		if indx > maxReach {
			return false;
		}
		maxReach = max(maxReach , indx + num);
		if maxReach >= goalIndex {
			return true
		}
	}
	return true
}
