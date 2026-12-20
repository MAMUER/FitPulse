package profanity

import "testing"

func TestContains(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"Михаил", false},
		{"Alice", false},
		{"", false},
		{"хуй", true},
		{"Х*У*Й", true},
		{"f.u.c.k", true},
		{"fuck", true},
		{"bitch", true},
		{"nice guy", false},
		{"Отклонённое блюдо", false},
		{"Хлеб и мебель", false},
		{"ёбаный", true},
		{"заебал", true},
	}
	for _, tt := range tests {
		if got := Contains(tt.in); got != tt.want {
			t.Errorf("Contains(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
