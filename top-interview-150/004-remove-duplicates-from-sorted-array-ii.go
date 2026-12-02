package main

import (
	"fmt"
)

func main() {
	fmt.Println("Case 1");
	fmt.Println(removeDuplicates([]int{1, 1, 1, 2, 2, 3}))
	fmt.Println("Case 2");
	fmt.Println(removeDuplicates([]int{0, 0, 1, 1, 1, 1, 2, 3, 3}))

}


func removeDuplicates(nums []int) int {
    freqArr := make(map[int]int)
		k := 0;
		for _ , num := range nums {
			if freqArr[num] < 2 {
                freqArr[num]++
				nums[k] = num
				k++
			}
		}

		return k
}
