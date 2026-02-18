package valueobject

import (
	"errors"
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type Email struct {
	value string
}

func NewEmail(raw string) (Email, error) {
	trimmed := strings.TrimSpace(strings.ToLower(raw))
	if trimmed == "" {
		return Email{}, errors.New("email cannot be empty")
	}
	if !emailRegex.MatchString(trimmed) {
		return Email{}, errors.New("invalid email format")
	}
	return Email{value: trimmed}, nil
}

func (e Email) String() string {
	return e.value
}
