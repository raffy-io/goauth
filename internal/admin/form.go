package admin

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

type AdminForm struct {
	Email    string
	Password string
	Errors   map[string]string
}

func NewAdminForm(email, password string) *AdminForm {
	return &AdminForm{
		Email:    strings.TrimSpace(email),
		Password: strings.TrimSpace(password),
		Errors:   make(map[string]string),
	}
}

func (f *AdminForm) Valid() bool {
	return len(f.Errors) == 0
}

func (f *AdminForm) AddError(field, message string) {
	if f.Errors == nil {
		f.Errors = make(map[string]string)
	}

	f.Errors[field] = message
}

func (f *AdminForm) Validate() {
	if isEmpty(f.Email) {
		f.AddError("email", "Please enter your email address")
	} else if !isValidEmail(f.Email) {
		f.AddError("email", "Please enter a valid email address")
	}

	if isEmpty(f.Password) {
		f.AddError("password", "Password is required")
	}

	if checkRuneRange(f.Password, 3, 60) {
		f.AddError("password", "password must be between 3 and 60 characters")
	}
}

// Helpers
func checkRuneRange(value string, min, max int) bool {
	count := utf8.RuneCountInString(value)
	return count < min || count > max
}

func isEmpty(value string) bool {
	return value == ""
}

func isValidEmail(email string) bool {
	if email == "" {
		return false
	}

	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}

	// mail.ParseAddress allows "Name <a@b.com>", so ensure plain address matches
	if addr.Address != email {
		return false
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 || !strings.Contains(parts[1], ".") {
		return false
	}

	return true
}
