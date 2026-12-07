func isAnagram(s string, t string) bool {
	n := len(s)
	v := len(t)

	if n != v {
		return false
	}

	m := make(map[string] int)

	for i := 0; i<n; i++{
		m[string(s[i])] += 1
		m[string(t[i])] -= 1
	}

	for _, i := range m{
		if i != 0{
			return false
		}
	}

	return true
}
