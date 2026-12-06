

func hasDuplicate(arr []int) bool {
	m := make(map[int]bool)

	for _, val := range arr{
		if m[val]{
			return true
		}
		m[val] = true
	}

	return false ;
}
