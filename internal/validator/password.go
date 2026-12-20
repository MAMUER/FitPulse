package validator

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MinPasswordLength = 8

var (
	ErrPasswordTooShort       = errors.New("password must be at least 8 characters")
	ErrPasswordMissingLetter  = errors.New("password must contain a letter")
	ErrPasswordMissingUpper   = errors.New("password must contain an uppercase letter")
	ErrPasswordMissingLower   = errors.New("password must contain a lowercase letter")
	ErrPasswordMissingDigit   = errors.New("password must contain a digit")
	ErrPasswordMissingSpecial = errors.New("password must contain a special character")
	ErrPasswordSequential     = errors.New("password must not contain sequential characters")
	ErrPasswordCommonWord     = errors.New("password must not contain common words")
	ErrPasswordDate           = errors.New("password must not contain dates or years")
	ErrPasswordRepeated       = errors.New("password must not contain repeated characters")
)

var keyboardRows = []string{
	"qwertyuiop",
	"asdfghjkl",
	"zxcvbnm",
	"1234567890",
	"йцукенгшщзхъ",
	"фывапролджэ",
	"ячсмитьбюё",
}

var keyboardSequences = buildKeyboardSequences()

var commonPasswordWords = []string{
	"password",
	"passw0rd",
	"passwd",
	"qwerty",
	"qwertz",
	"azerty",
	"admin",
	"administrator",
	"root",
	"user",
	"test",
	"guest",
	"login",
	"letmein",
	"welcome",
	"monkey",
	"dragon",
	"football",
	"baseball",
	"iloveyou",
	"sunshine",
	"princess",
	"trustno1",
	"master",
	"secret",
	"changeme",
	"default",
	"fitness",
	"fitpulse",
	"pulse",
	"workout",
	"training",
	"health",
	"sport",
	"coach",
	"trainer",
	"muscle",
	"cardio",
	"protein",
	"nutrition",
	"runner",
	"diet",
	"yoga",
	"pass",
	"love",
	"birthday",
	"birthdate",
	"qazwsx",
	"1q2w3e4r",
	"1qaz2wsx",
	"пароль",
	"привет",
	"йцукен",
	"фыва",
	"админ",
	"фитпульс",
	"тренировка",
	"здоровье",
	"спорт",
	"фитнес",
	"секрет",
	"рождения",
	"датарождения",
	"годрождения",
}

var (
	separatedDateRegex = regexp.MustCompile(`(0?[1-9]|[12][0-9]|3[01])[.\-_/](0?[1-9]|1[0-2])[.\-_/]([0-9]{2}|[0-9]{4})`)
	yearRegex          = regexp.MustCompile(`(19|20)[0-9]{2}`)
	eightDigitsRegex   = regexp.MustCompile(`[0-9]{8}`)
)

func buildKeyboardSequences() map[string]struct{} {
	sequences := make(map[string]struct{})
	for _, row := range keyboardRows {
		runes := []rune(row)
		reversed := make([]rune, len(runes))
		for i := range runes {
			reversed[len(runes)-1-i] = runes[i]
		}
		for _, sequence := range [][]rune{runes, reversed} {
			for i := 0; i+3 <= len(sequence); i++ {
				sequences[string(sequence[i:i+3])] = struct{}{}
			}
		}
	}
	return sequences
}

func passwordCharClasses(password string) (hasLetter, hasUpper, hasLower, hasDigit, hasSpecial bool) {
	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasLetter = true
			hasUpper = true
		case unicode.IsLower(r):
			hasLetter = true
			hasLower = true
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsSpace(r):
		default:
			hasSpecial = true
		}
	}
	return hasLetter, hasUpper, hasLower, hasDigit, hasSpecial
}

func passwordClassError(hasLetter, hasUpper, hasLower, hasDigit, hasSpecial bool) error {
	switch {
	case !hasLetter:
		return ErrPasswordMissingLetter
	case !hasUpper:
		return ErrPasswordMissingUpper
	case !hasLower:
		return ErrPasswordMissingLower
	case !hasDigit:
		return ErrPasswordMissingDigit
	case !hasSpecial:
		return ErrPasswordMissingSpecial
	default:
		return nil
	}
}

func passwordPatternError(password, lower string) error {
	switch {
	case containsSequentialPattern(lower):
		return ErrPasswordSequential
	case containsCommonPasswordWord(lower):
		return ErrPasswordCommonWord
	case containsDateOrYear(password):
		return ErrPasswordDate
	case containsRepeatedPattern(lower):
		return ErrPasswordRepeated
	default:
		return nil
	}
}

func ValidatePassword(password string) error {
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return ErrPasswordTooShort
	}
	if err := passwordClassError(passwordCharClasses(password)); err != nil {
		return err
	}
	return passwordPatternError(password, strings.ToLower(password))
}

func containsSequentialPattern(lower string) bool {
	runes := []rune(lower)
	for i := 0; i+3 <= len(runes); i++ {
		if _, ok := keyboardSequences[string(runes[i:i+3])]; ok {
			return true
		}
	}
	for i := 0; i+3 <= len(runes); i++ {
		a, b, c := runes[i], runes[i+1], runes[i+2]
		allDigits := unicode.IsDigit(a) && unicode.IsDigit(b) && unicode.IsDigit(c)
		allLetters := unicode.IsLetter(a) && unicode.IsLetter(b) && unicode.IsLetter(c)
		if !allDigits && !allLetters {
			continue
		}
		if (b == a+1 && c == b+1) || (b == a-1 && c == b-1) {
			return true
		}
	}
	return false
}

func containsCommonPasswordWord(lower string) bool {
	for _, word := range commonPasswordWords {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

func containsDateOrYear(password string) bool {
	return yearRegex.MatchString(password) ||
		eightDigitsRegex.MatchString(password) ||
		separatedDateRegex.MatchString(password)
}

func containsRepeatedPattern(lower string) bool {
	runes := []rune(lower)
	for start := 0; start < len(runes); start++ {
		if hasRepeatedBlockAt(runes, start) {
			return true
		}
	}
	return false
}

func hasRepeatedBlockAt(runes []rune, start int) bool {
	for size := 1; size <= 4 && start+size*2 <= len(runes); size++ {
		if repeatedBlockCount(runes, start, size) >= minBlockRepeats(size) {
			return true
		}
	}
	return false
}

func repeatedBlockCount(runes []rune, start, size int) int {
	repeats := 1
	for start+(repeats+1)*size <= len(runes) && runesEqual(runes[start+repeats*size:start+(repeats+1)*size], runes[start:start+size]) {
		repeats++
	}
	return repeats
}

func minBlockRepeats(size int) int {
	if size == 1 {
		return 3
	}
	return 2
}

func runesEqual(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
