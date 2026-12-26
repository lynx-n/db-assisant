package utils

import (
	"fmt"
	"strings"
	"unicode"
)

func HasPrefix(s, prefix string, caseSensitive bool) bool {
	if caseSensitive {
		return strings.HasPrefix(s, prefix)
	}
	return strings.HasPrefix(strings.ToLower(s), strings.ToLower(prefix))
}

func HasSuffix(s, suffix string, caseSensitive bool) bool {
	if caseSensitive {
		return strings.HasSuffix(s, suffix)
	}
	return strings.HasSuffix(strings.ToLower(s), strings.ToLower(suffix))
}

func RemoveDuplicate(c []string) []string {
	seen := make(map[string]struct{}, len(c))
	result := make([]string, 0, len(c))
	for _, v := range c {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		result = append(result, v)
	}
	return result
}

// SupplementalQuotationMarks 在不破坏已有引号的情况下给标识符补反引号。
func SupplementalQuotationMarks(s string) string {
	if s == "" {
		return ""
	}
	end := len(s) - 1
	if s[0] != s[end] {
		return fmt.Sprintf("`%s`", s)
	}
	if s[0] != '\'' && s[0] != '"' && s[0] != '`' {
		return fmt.Sprintf("`%s`", s)
	}
	return s
}

func IsUpperAndLowerLetterMixed(s string) bool {
	if len(s) == 1 {
		return false
	}
	var isUpper bool
	seen := false
	for _, r := range s {
		if !unicode.IsLetter(r) {
			continue
		}
		if !seen {
			isUpper = unicode.IsUpper(r)
			seen = true
			continue
		}
		if unicode.IsUpper(r) != isUpper {
			return true
		}
	}
	return false
}

func StringsContains(array []string, ele string) bool {
	for _, a := range array {
		if ele == a {
			return true
		}
	}
	return false
}

func IsPrefixSubStrArray(arr []string, prefix []string) bool {
	if len(prefix) > len(arr) {
		return false
	}
	for i := range prefix {
		if arr[i] != prefix[i] {
			return false
		}
	}
	return true
}
