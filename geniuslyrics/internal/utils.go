package utils

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

func FormatFilename(s string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), " ", "_")
}

func CleanStr(s string) string {
	normalized := norm.NFKC.String(s)
	var b strings.Builder
	for _, r := range normalized {
		if r == '\u200b' || r == '\u200c' || r == '\u200d' || r == '\ufeff' {
			continue
		}
		if unicode.IsPunct(r) {
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return strings.TrimSpace(b.String())
}

func SanitizeFilename(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r <= 0x1f {
			continue
		}
		switch r {
		case '<', '>', ':', '"', '/', '\\', '|', '?', '*':
			continue
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func DefaultFilename(prefix, name string, n int, ext string) string {
	cleanExt := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
	cleanPrefix := FormatFilename(SanitizeFilename(prefix))
	cleanName := FormatFilename(SanitizeFilename(name))

	if cleanPrefix == "" {
		cleanPrefix = "lyrics"
	}
	if cleanName == "" {
		cleanName = "output"
	}
	if cleanExt == "" {
		cleanExt = "txt"
	}

	var filename string
	if n > 0 {
		filename = fmt.Sprintf("%s_%s_%d_songs.%s", cleanPrefix, cleanName, n, cleanExt)
	} else {
		filename = fmt.Sprintf("%s_%s.%s", cleanPrefix, cleanName, cleanExt)
	}
	return SanitizeFilename(filename)
}
