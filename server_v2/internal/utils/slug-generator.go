package utils

import (
	"regexp"
	"strings"
)

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]+`)

func GenerateSlug(text string) string {
	text = strings.ToLower(strings.TrimSpace(text))
	text = nonAlphanumeric.ReplaceAllString(text, "-")
	return strings.Trim(text, "-")
}
