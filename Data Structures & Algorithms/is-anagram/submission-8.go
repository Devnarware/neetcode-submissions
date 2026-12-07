func isAnagram(s string, t string) bool {
	n := len(s)
	v := len(t)

	if n != v {
		return false
	}

	m := [26]int{}

	for i := 0; i<n; i++{
		m[s[i] - 'a'] += 1
		m[t[i] - 'a'] -= 1
	}

	for _, i := range m{
		if i != 0{
			return false
		}
	}

	return true
}
