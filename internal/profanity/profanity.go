// Пакет profanity — фильтр нецензурных выражений.
package profanity

import "strings"

var patterns = []string{
	"хуй", "хуё", "хуя", "бля", "еба", "еб", "пизд", "мудак", "гандон",
	"сука", "залуп", "долбо", "уеб", "выеб", "нахуй", "нах",
	"fuck", "shit", "bitch", "asshole", "bastard", "dick", "cunt", "whore", "slut",
}

func normalize(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'а' && r <= 'я') || r == 'ё' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func Contains(s string) bool {
	norm := normalize(s)
	if norm == "" {
		return false
	}
	for _, p := range patterns {
		if strings.Contains(norm, p) {
			return true
		}
	}
	return false
}
