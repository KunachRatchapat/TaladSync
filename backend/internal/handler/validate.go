package handler

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxTextLen      = 100
	maxShortTextLen = 50
)

var phonePattern = regexp.MustCompile(`^0\d{9}$`)

func cleanText(s string, max int) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > max {
		return "", false
	}
	return s, true
}

func cleanOptionalText(s string, max int) (string, bool) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > max {
		return "", false
	}
	return s, true
}

func cleanPhone(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if !phonePattern.MatchString(s) {
		return "", false
	}
	return s, true
}
