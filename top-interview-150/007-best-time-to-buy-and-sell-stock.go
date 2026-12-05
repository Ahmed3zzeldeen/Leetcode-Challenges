package main

import (
	"fmt"
)

func main() {
	fmt.Println("Case 1");
	fmt.Println(maxProfit([]int{7, 1, 5, 3, 6, 4}))
	fmt.Println("Case 2");
	fmt.Println(maxProfit([]int{7, 6, 4, 3, 1}))
}

func maxProfit(prices []int) int {
  buyPrice , maxProfit := prices[0] , 0;
	for i := 1; i < len(prices); i++ {
		if prices[i] < buyPrice {
			buyPrice = prices[i];
		} else if prices[i] - buyPrice > maxProfit {
			maxProfit = prices[i] - buyPrice
		}
	}
	return maxProfit;
}