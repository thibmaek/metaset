package domain

import "strings"

// NormalizeYear returns a 4-digit year string. If the input looks like a full
// date (e.g. 20220108 or 2022-01-08), it extracts the year (first 4 digits).
// Otherwise it returns up to the first 4 digits of the input. Empty or
// non-digit input returns "".
func NormalizeYear(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var digits []rune
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits = append(digits, r)
			if len(digits) == 4 {
				break
			}
		}
	}
	if len(digits) == 0 {
		return ""
	}
	return string(digits)
}
