package twosum

func Solution(nums []int, target int) []int {
	seen := map[int]int{}

	for i := range nums {
		if _, ok := seen[target-nums[i]]; ok {
			return []int{seen[target-nums[i]], i}
		}

		seen[nums[i]] = i
	}

	return []int{}
}
