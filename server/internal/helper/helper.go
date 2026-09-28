package helper

import (
	"regexp"
	"strings"
)

var invalidSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(value string) string {
	value = strings.ToLower(
		strings.TrimSpace(value),
	)

	value = invalidSlugChars.ReplaceAllString(
		value,
		"-",
	)

	return strings.Trim(value, "-")
}
