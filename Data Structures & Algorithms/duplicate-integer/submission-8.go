import "slices"

func hasDuplicate(arr []int) bool {
	n := len(arr)
	slices.Sort(arr)

	for i := 0; i<n-1; i++{
		if arr[i] == arr[i+1] {
			return true
		}
	}

	return false ;
}
