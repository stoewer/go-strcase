// Copyright (c) 2017, A. Stoewer <adrian.stoewer@rz.ifi.lmu.de>
// All rights reserved.

package strcase

import (
	"strings"
)

// UpperCamelCase converts a string into camel case starting with a upper case letter.
func UpperCamelCase(s string) string {
	return camelCase(s, true)
}

// LowerCamelCase converts a string into camel case starting with a lower case letter.
func LowerCamelCase(s string) string {
	return camelCase(s, false)
}

func camelCase(s string, upper bool) string {
	s = strings.TrimSpace(s)
	buffer := make([]rune, 0, len(s))

	runes := []rune(s)
	for i, curr := range runes {
		if isDelimiter(curr) {
			continue
		}
		var prev, next rune
		if i > 0 {
			prev = runes[i-1]
		}
		if i+1 < len(runes) {
			next = runes[i+1]
		}
		if len(buffer) == 0 && !upper {
			buffer = append(buffer, toLower(curr))
		} else if (i > 0 && isDelimiter(prev)) || (upper && i == 0) {
			buffer = append(buffer, toUpper(curr))
		} else if i > 0 && isLower(prev) {
			buffer = append(buffer, curr)
		} else if isUpper(prev) && isUpper(curr) && isLower(next) {
			// Assume a case like "R" for "XRequestId"
			buffer = append(buffer, curr)
		} else if isUpper(curr) && isDigit(prev) {
			// Preserve uppercase letters after numbers
			buffer = append(buffer, curr)
		} else {
			buffer = append(buffer, toLower(curr))
		}
	}

	return string(buffer)
}
