package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Case 1");
	fmt.Println(hIndex([]int{3,0,6,1,5}))
	fmt.Println("Case 2");
	fmt.Println(hIndex([]int{1,3,1}))
}

func hIndex(citations []int) int {
	h := 0;

	sort.Slice(citations , func(i, j int) bool {
		return citations[i] > citations[j];
	})

	for indx, value := range citations {
		if value >= indx+1 {
			h = indx + 1;
		} else {
			break
		}
	}
	
	return h;
}
