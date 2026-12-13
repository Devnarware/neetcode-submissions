func isPalindrome(s string) bool {
	i := 0
	j := len(s) -1

	s = strings.ToLower(s)

	char := []rune(s)

	for i < j{
		for i<j && !isAlphaNumeric(char[i]){
			i++
		}
		for i<j && !isAlphaNumeric(char[j]){
			j--
		}

		if char[j] != char[i]{
			return false
		}

		i++
		j--
	}

	return true

}

func isAlphaNumeric(c rune) bool{
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z' || ('0' <= c && c <= '9'))
}
