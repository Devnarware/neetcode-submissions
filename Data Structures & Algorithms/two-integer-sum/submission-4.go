func twoSum(nums []int, target int) []int {
    // n := len(nums)
	m := make(map[int]int)

	for i, val := range nums{
		m[val] = i
	}

	for idx, num := range nums{
		if i, found := m[target - num]; found && idx != i{
			return []int{idx, i}
		}
	}

	return []int{0, 0}
}
