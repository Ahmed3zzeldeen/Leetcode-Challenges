package main

import (
	"fmt"
)

func main() {
	fmt.Println("Case 1");
	fmt.Println(jump([]int{2,3,1,1,4}))
	fmt.Println("Case 2");
	fmt.Println(jump([]int{2,3,0,1,4}))
}

func jump(nums []int) int {
  n := len(nums);
	i := 0;
	maxReachable := 0;
	lastJumpedPos := 0;
	jumps := 0;

	for lastJumpedPos < n - 1 {
		maxReachable = max(maxReachable , i + nums[i]);
		
		if i == lastJumpedPos {
			lastJumpedPos = maxReachable;
			jumps++;
		}
		
		i++;
	}
	return jumps;
}
