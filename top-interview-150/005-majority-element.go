package main;

func main() {
	fmt.Println("Case 1");
	fmt.Println(majorityElement([]int{3, 2, 3}))
	fmt.Println("Case 2");
	fmt.Println(majorityElement([]int{2, 2, 1, 1, 1, 2, 2}))
}


func majorityElement(nums []int) int {
  var m = nums[0];
	mFreq = 1;
	for _ , num := range nums {
		if mFreq == 0 {
			m = num;
		}
		
		if num == m {
			mFreq++;
		} else {
			mFreq--
		}
	}
	return m;
}