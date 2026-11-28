// Пакет sanitize очищает строки и структуры от HTML/XSS.
package sanitize

import (
	"strings"
)

func String(s string) string {
	if s == "" {
		return s
	}

	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	s = strings.ReplaceAll(s, `'`, "&#39;")
	s = strings.ReplaceAll(s, `\`, `\\`)

	return s
}

func LogString(s string) string {
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7F {
			return -1
		}
		return r
	}, s)
}

func Strings(items []string) []string {
	if items == nil {
		return nil
	}

	result := make([]string, len(items))
	for i, item := range items {
		result[i] = String(item)
	}
	return result
}

func MapStringString(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}

	result := make(map[string]string, len(m))
	for k, v := range m {
		result[k] = String(v)
	}
	return result
}

func MapStringInterface(m map[string]interface{}) map[string]interface{} {
	if m == nil {
		return nil
	}

	result := make(map[string]interface{}, len(m))
	for k, v := range m {
		switch val := v.(type) {
		case string:
			result[k] = String(val)
		case []string:
			sanitized := make([]string, len(val))
			for i, s := range val {
				sanitized[i] = String(s)
			}
			result[k] = sanitized
		case map[string]interface{}:
			result[k] = MapStringInterface(val)
		case map[string]string:
			result[k] = MapStringString(val)
		default:
			result[k] = v
		}
	}
	return result
}
