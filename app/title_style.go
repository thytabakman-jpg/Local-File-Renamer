package main

import (
	"localrenamer/internal/naming"
	"regexp"
	"strings"
)

var titleWord = regexp.MustCompile(`[\pL\pN][\pL\pM\pN]*(?:['’][\pL\pM\pN]+)*`)
var uppercaseCourseField = regexp.MustCompile(`^[A-Z]{2,5}(?:[ -]+)?[1-9][0-9]{2,3}[A-Z]?$`)
var titleInitialisms = map[string]string{
	"ADHD": "ADHD", "AI": "AI", "APA": "APA", "ASD": "ASD", "ABA": "ABA",
	"ACT": "ACT", "AEDP": "AEDP", "CBT": "CBT", "CRPO": "CRPO", "DBT": "DBT",
	"DSM": "DSM", "EFT": "EFT", "TF": "TF", "EMDR": "EMDR", "ERP": "ERP", "ICD": "ICD",
	"IFS": "IFS", "MCC": "MCC", "MCQ": "MCQ", "OCD": "OCD", "PTSD": "PTSD",
	"REBT": "REBT", "RP": "RP", "SUD": "SUD",
	"CPU": "CPU", "CSV": "CSV", "DNA": "DNA", "DOI": "DOI", "FAQ": "FAQ",
	"GPU": "GPU", "HTML": "HTML", "HTTP": "HTTP", "HTTPS": "HTTPS", "ISBN": "ISBN",
	"JSON": "JSON", "MLA": "MLA", "MRI": "MRI", "NASA": "NASA", "OCR": "OCR",
	"PDF": "PDF", "PDFS": "PDFs", "RAM": "RAM", "RNA": "RNA", "SQL": "SQL",
	"PNAS": "PNAS", "ISSN": "ISSN", "URL": "URL", "USB": "USB", "WHO": "WHO", "XML": "XML",
}

func smallTitleWord(s string) bool { return naming.SmallTitleWord(s) }

func titleSpaces(s string) string { return clean(strings.ReplaceAll(s, "_", " ")) }

func capFirst(s string) string { return naming.CapFirst(s) }

func readableTitle(s string) string {
	return naming.ReadableTitle(titleSpaces(s), titleWord, uppercaseCourseField, titleInitialisms)
}

func readableName(name string, folder bool) string {
	stem, ext := name, ""
	if !folder {
		stem, ext = baseName(name), extension(name)
	}
	if strings.HasPrefix(stem, ".") || !meaningful(titleSpaces(stem)) {
		return name
	}
	if !folder {
		switch strings.ToUpper(stem) {
		case "README", "LICENSE", "LICENCE", "COPYING", "AUTHORS", "CHANGELOG", "NOTICE", "MAKEFILE":
			return name
		}
	}
	parts := separator.Split(titleSpaces(stem), -1)
	for i := range parts {
		parts[i] = readableTitle(parts[i])
	}
	title := strings.Join(parts, " - ")
	if reserved.MatchString(title) {
		title = "File - " + title
	}
	return title + ext
}
