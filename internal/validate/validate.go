// Package validate provides lightweight, explicit, input validation helpers.
package validate

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

var validSlugRe = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// Validator collects field-level validation failures keyed by field name.
type Validator struct {
	Errors map[string]string
}

// New returns an empty Validator ready to collect field errors.
func New() *Validator {
	return &Validator{Errors: make(map[string]string)}
}

// Valid reports whether no validation errors have been recorded.
func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

// AddError records an error for key if one has not already been recorded.
func (v *Validator) AddError(key, message string) {
	if _, exists := v.Errors[key]; !exists {
		v.Errors[key] = message
	}
}

// Check records an error for key when ok is false.
func (v *Validator) Check(ok bool, key, message string) {
	if !ok {
		v.AddError(key, message)
	}
}

// NotBlank reports whether value contains at least one non-whitespace rune.
func NotBlank(value string) bool {
	return strings.TrimSpace(value) != ""
}

// MinRunes reports whether value has at least n Unicode runes.
func MinRunes(value string, n int) bool {
	return utf8.RuneCountInString(value) >= n
}

// MaxRunes reports whether value has at most n Unicode runes.
func MaxRunes(value string, n int) bool {
	return utf8.RuneCountInString(value) <= n
}

// ValidSlug reports whether value matches Alphanumeric with '-' and '_'.
func ValidSlug(value string) bool {
	return validSlugRe.MatchString(value)
}

// ValidURL reports whether value is a valid URL.
func ValidURL(value string) bool {
	u, err := url.Parse(value)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}
