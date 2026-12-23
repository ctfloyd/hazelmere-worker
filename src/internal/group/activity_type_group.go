package group

import (
	"regexp"
	"strings"
)

var illegalEnumCharacters = regexp.MustCompile(`['\-_:()]`)

func toActivityTypeValue(name string) string {
	cleaned := illegalEnumCharacters.ReplaceAllString(name, "")
	return strings.ToUpper(strings.ReplaceAll(cleaned, " ", "_"))
}
