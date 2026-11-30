package wordcount

import (
    "strings"
    "unicode"
)

type Frequency map[string]int

func WordCount(phrase string) Frequency {
	freq := make(Frequency)
    words := strings.FieldsFunc(phrase, func(r rune) bool {
        return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\''
    })

    for _, word := range words {
        word = strings.Trim(word, "'")
        if word == "" {
            continue
        }
        freq[strings.ToLower(word)]++
    }
    return freq
}
