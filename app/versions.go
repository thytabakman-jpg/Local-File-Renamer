package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

func versionKey(name string) string {
	stem := baseName(name)
	paper := parsePaperName(stem)
	course, title := paper.course, norm(paper.title)
	if course == "" || title == "" || photoExtension(name) {
		return ""
	}
	return course + "|" + title
}

func groupVersionCopies(items []entry) map[string][]int {
	groups := make(map[string][]int)
	for i, item := range items {
		if item.Skip || item.Folder {
			continue
		}
		key := versionKey(filepath.Base(item.Path))
		if key != "" {
			groups[key] = append(groups[key], i)
		}
	}
	return groups
}

func compareVersionNumbers(a, b string) int {
	left, right := strings.Split(a, "."), strings.Split(b, ".")
	component := func(parts []string, i int) string {
		if i >= len(parts) {
			return ""
		}
		v := parts[i]
		for _, c := range v {
			if c < '0' || c > '9' {
				return "" // Preserve the unknown-version fallback.
			}
		}
		return strings.TrimLeft(v, "0")
	}
	for i := 0; i < max(len(left), len(right)); i++ {
		x, y := component(left, i), component(right, i)
		if len(x) < len(y) {
			return -1
		}
		if len(x) > len(y) {
			return 1
		}
		if cmp := strings.Compare(x, y); cmp != 0 {
			return cmp
		}
	}
	return 0
}

func (s *session) compareVersionCopies(index int, proposed string) string {
	items := s.manifest.Items
	current := items[index]
	key := versionKey(filepath.Base(current.Path))
	if key == "" {
		key = versionKey(proposed)
	}
	siblings := s.versionGroups[key]
	type copyVersion struct {
		version, path string
		modified      int64
	}
	var copies []copyVersion
	for _, i := range siblings {
		if i == index {
			continue
		}
		item := items[i]
		version, known := readVersion(baseName(filepath.Base(item.Path)))
		if !known {
			version = "?"
		}
		path, err := filepath.Rel(s.manifest.Root, item.Path)
		if err != nil {
			path = item.Path
		}
		copies = append(copies, copyVersion{version, path, item.Modified})
	}
	if len(copies) == 0 {
		return "No matching title and course in this scan"
	}
	slices.SortStableFunc(copies, func(a, b copyVersion) int {
		if cmp := compareVersionNumbers(b.version, a.version); cmp != 0 {
			return cmp
		}
		if a.modified > b.modified {
			return -1
		}
		if a.modified < b.modified {
			return 1
		}
		return strings.Compare(a.path, b.path)
	})
	modified := func(t int64) string {
		if t == 0 {
			return "modification time unavailable"
		}
		return "modified " + time.Unix(0, t).Local().Format("2006-01-02 15:04:05 -07:00")
	}
	var rows []string
	for _, copy := range copies {
		rows = append(rows, fmt.Sprintf("%s (version %s, %s)", copy.path, copy.version, modified(copy.modified)))
	}
	return fmt.Sprintf("This file: %s. Matching title and course, highest numbered first: %s", modified(current.Modified), strings.Join(rows, " | "))
}

const pendingVersion = "Version Pending"
const versionPendingNote = "Version ? (unresolved)"

var takeVersion = regexp.MustCompile(`(?i)^take[ _-]+(one|two|three|four|five|six|seven|eight|nine|ten|[1-9]\d*)$`)
var markedVersion = regexp.MustCompile(`(?i)^(?:v(?:ersion)?|draft)[ _.\-]*([1-9]\d*(?:\.\d+)*)$`)
var plainVersion = regexp.MustCompile(`^[1-9]\d{0,2}(?:\.\d+)*$`)
var copyLabel = regexp.MustCompile(`(?i)\s*(?:\[(?:copy|duplicate)\s*\d*\]|\(\d+\))\s*$`)
var bracketedStatus = regexp.MustCompile(`(?i)\s*[\[(](?:final|done|complete|completed|finished)[\])]\s*$`)
var bracketedVersion = regexp.MustCompile(`(?i)\s*[\[(]((?:v(?:ersion)?|draft)[ _.\-]*[1-9]\d*(?:\.\d+)*)[\])]\s*$`)
var bracketedTake = regexp.MustCompile(`(?i)\s*[\[(](take[ _-]+(?:one|two|three|four|five|six|seven|eight|nine|ten|[1-9]\d*))[\])]\s*$`)

type paperName struct {
	title, course, version string
	conflict               bool
}

func versionToken(part string) string {
	if plainVersion.MatchString(part) {
		return part
	}
	if m := markedVersion.FindStringSubmatch(part); m != nil {
		return m[1]
	}
	if m := takeVersion.FindStringSubmatch(part); m != nil {
		words := []string{"one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten"}
		if i := slices.Index(words, strings.ToLower(m[1])); i >= 0 {
			return fmt.Sprint(i + 1)
		}
		return m[1]
	}
	return ""
}

func parsePaperName(stem string) paperName {
	stem = titleSpaces(alternateSeparator.Replace(stem))
	var p paperName
	var title, numbers []string
	parts := separator.Split(stem, -1)
	for i, part := range parts {
		part = strings.TrimSpace(bracketedStatus.ReplaceAllString(strings.TrimSpace(part), ""))
		// The first segment is the title unless it is an explicit course or version field.
		// Keep words such as Final or Version 2 inside the title.
		marked := bracketedVersion.FindStringSubmatchIndex(part)
		if marked == nil {
			marked = bracketedTake.FindStringSubmatchIndex(part)
		}
		if m := marked; m != nil {
			numbers = append(numbers, versionToken(part[m[2]:m[3]]))
			part = strings.TrimSpace(part[:m[0]])
		}
		field := part
		if i > 0 || getCourse(stripStatus(part), true) != "" {
			field = copyLabel.ReplaceAllString(field, "")
		}
		fieldTrimmed := strings.Trim(strings.TrimSpace(field), "[]() ")
		versionField := fieldTrimmed
		if i > 0 {
			versionField = stripStatus(fieldTrimmed)
		}
		if n := versionToken(versionField); n != "" {
			numbers = append(numbers, n)
			continue
		}
		statusFree := stripStatus(field)
		if course := getCourse(statusFree, true); course != "" {
			if p.course == "" {
				p.course = course
			}
			continue
		}
		if i > 0 && (strings.EqualFold(fieldTrimmed, pendingVersion) || stripStatus(fieldTrimmed) == "") {
			continue
		}
		if part != "" {
			title = append(title, part)
		}
	}
	p.title = strings.Join(title, " - ")
	for _, number := range numbers {
		if number == "" {
			continue
		}
		if p.version == "" {
			p.version = number
		} else if p.version != number {
			p.conflict = true
		}
	}
	if p.conflict {
		p.version = ""
	}
	return p
}

func readVersion(stem string) (string, bool) {
	p := parsePaperName(stem)
	return p.version, p.version != ""
}

var meaningfulSuffix = regexp.MustCompile(`(?i)\s+(\((?:v(?:ersion)?|draft)[ _.-]*\d+(?:\.\d+)*\)|(?:v(?:ersion)?|draft)[ _.-]*\d+(?:\.\d+)*|\d[\d.]*|[A-Z]+[-_]\d+)$`)

// Preserve an already identified explicit document version when a replacement
// title includes a version marker. Extracted headings can repeat the version
// and add publication dates; neither is sufficient evidence for a rename.
var explicitDocumentVersion = regexp.MustCompile(`(?i)(?:^|[ _(\[])(?:v(?:ersion)?|draft)[ _.-]*([0-9]+(?:\.[0-9]+)*)(?:$|[ _)\]])`)

func explicitTitleVersion(s string) string {
	m := explicitDocumentVersion.FindStringSubmatch(strings.TrimSpace(s))
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

var duplicateVersion = regexp.MustCompile(`(?i)(?:^|[ _-]+|[\[(])(?:version|rev|draft|v)[ ._-]*([0-9]+(?:\.[0-9]+)*)[\])]?$`)
var duplicateCopySuffix = regexp.MustCompile(`(?i)\s*(?:\([0-9]+\)|[ _-]+copy(?:[ _-]*[0-9]+)?)$`)

func duplicateFilenameParts(stem string) (name, version string, copyName bool) {
	name = stem
	for {
		if suffix := duplicateCopySuffix.FindStringIndex(name); suffix != nil {
			name, copyName = name[:suffix[0]], true
			continue
		}
		match := duplicateVersion.FindStringSubmatchIndex(name)
		if match == nil || version != "" {
			return strings.TrimRight(name, " _-"), version, copyName
		}
		name, version = name[:match[0]], name[match[2]:match[3]]
	}
}
