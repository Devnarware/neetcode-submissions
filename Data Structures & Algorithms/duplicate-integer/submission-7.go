func hasDuplicate(arr []int) bool {
	n := len(arr)
	for i := 0; i<n; i++{
		for j := i+1; j<n; j++{
			if  arr[i] == arr[j]{
				return true;
			}
		}
	}

	return false ;
}
