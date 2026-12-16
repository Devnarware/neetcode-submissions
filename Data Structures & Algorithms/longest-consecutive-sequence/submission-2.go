func longestConsecutive(nums []int) int {

	n := len(nums)

	if n < 2{
		return n
	}

	slices.Sort(nums)

	count := 1
	max := 1

	for i := 1; i<n; i++{
		if nums[i] == nums[i-1] + 1 {
			count++
		}else if nums[i] != nums[i-1]{
			count = 1
		}

		max = maxInt(max, count)
	}

	return max
}


func maxInt(a, b int) int{
	if a>b {
		return a
	}

	return b
}