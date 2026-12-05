// Package naming transforms admitted strings without filesystem or application state.
package naming

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func SmallTitleWord(s string) bool {
	switch s {
	case "a", "al", "an", "and", "as", "at", "but", "by", "et", "for", "from",
		"in", "into", "nor", "of", "on", "or", "per", "the", "to", "via", "with", "yet":
		return true
	}
	return false
}

func CapFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToTitle(r)) + s[n:]
}

// ReadableTitle uses caller-owned product naming policy and normalized input.
func ReadableTitle(s string, titleWord, uppercaseCourseField *regexp.Regexp, titleInitialisms map[string]string) string {
	if strings.ToUpper(s) != s || strings.ToLower(s) == s || uppercaseCourseField.MatchString(s) {
		return s
	}
	words := titleWord.FindAllStringIndex(s, -1)
	var out strings.Builder
	end := 0
	for i, bounds := range words {
		word := s[bounds[0]:bounds[1]]
		gap := s[end:bounds[0]]
		out.WriteString(gap)
		if exact, ok := titleInitialisms[word]; ok {
			out.WriteString(exact)
		} else if strings.IndexFunc(word, unicode.IsDigit) >= 0 {
			// Keep tokens like V2 and DSM5 intact.
			out.WriteString(word)
		} else {
			lower := strings.ToLower(word)
			if i != 0 && i != len(words)-1 && !strings.ContainsAny(gap, ":!?") && SmallTitleWord(lower) {
				out.WriteString(lower)
			} else {
				if at := strings.IndexAny(lower, "'’"); at == 1 && strings.ContainsRune("odl", rune(lower[0])) {
					_, n := utf8.DecodeRuneInString(lower[at:])
					split := at + n
					lower = lower[:split] + CapFirst(lower[split:])
				}
				out.WriteString(CapFirst(lower))
			}
		}
		end = bounds[1]
	}
	out.WriteString(s[end:])
	return out.String()
}

// CourseCode uses the caller-selected course-code pattern.
func CourseCode(s string, p *regexp.Regexp) string {
	for _, m := range p.FindAllStringSubmatch(s, -1) {
		prefix := strings.ToUpper(m[1])
		if !slices.Contains([]string{"VOL", "ISBN", "HTTP", "PAGE", "FIG", "YEAR", "TABLE", "NO", "ISSN", "COPY"}, prefix) {
			return prefix + " " + strings.ToUpper(m[2])
		}
	}
	return ""
}
