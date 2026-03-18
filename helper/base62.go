package helper

import "strings"

const (
	Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Base     = int64(len(Alphabet))
	ShortLen = 6
)

func Base62Encode(id int64) string {
	var res strings.Builder
	tempId := id
	for tempId > 0 {
		res.WriteByte(Alphabet[tempId%Base])
		tempId /= Base
	}

	s := res.String()
	for len(s) < ShortLen {
		s += "0"
	}

	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
