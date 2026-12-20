// Пакет profanity — фильтр нецензурных выражений.
package profanity

import "strings"

var patterns = []string{
	"хуй", "хуе", "хуя", "бля", "пизд", "мудак", "гандон",
	"сука", "залуп", "долбо", "уеб", "выеб", "нахуй", "нах",
	"заеб", "наеб", "проеб", "разъеб", "отъеб", "отьеб", "подъеб",
	"подьеб", "перееб", "доеб", "съеб", "сьеб", "объеб", "изъеб",
	"въеб", "поеб",
	"fuck", "shit", "bitch", "asshole", "bastard", "dick", "cunt", "whore", "slut",
}

func normalizeWord(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r == 'ё' {
			r = 'е'
		}
		if (r >= 'a' && r <= 'z') || (r >= 'а' && r <= 'я') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func wordHasProfanity(word string) bool {
	if strings.HasPrefix(word, "еб") {
		return true
	}
	for _, p := range patterns {
		if strings.Contains(word, p) {
			return true
		}
	}
	return false
}

func Contains(s string) bool {
	for _, word := range strings.Fields(strings.ToLower(s)) {
		norm := normalizeWord(word)
		if norm != "" && wordHasProfanity(norm) {
			return true
		}
	}
	return false
}
