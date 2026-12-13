package reversestring

func Reverse(input string) string {
	runes := []rune(input)
	reversed := make([]rune, len(runes))
	for i, r := range runes {
		reversed[len(runes)-1-i] = r
	}
	return string(reversed)
}
