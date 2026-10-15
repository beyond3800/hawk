package util

import (
	"unicode"
)

func ToSnake(s string) string {
	var newWords []rune
	for i, v := range s {
		if unicode.IsUpper(v){
			if i > 0 {
				newWords = append(newWords, '_')
			}
			newWords = append(newWords, unicode.ToLower(v))
			continue
		}
		newWords = append(newWords, v)
	}
	return string(newWords)
}