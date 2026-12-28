package members

import (
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/password"
)

const (
	maxName  = 80
	maxEmail = 120
)

func detail(field, code, msg string) apikit.Detail {
	return apikit.Detail{Field: field, Code: code, Message: msg}
}

// invalid is a 422. With one problem the sentence is that problem's, so a
// message that names a limit reads "At most 80 characters." as it stands.
func invalid(details []apikit.Detail) *apikit.Error {
	if len(details) == 1 && details[0].Message != "" {
		return apikit.E(http.StatusUnprocessableEntity, apikit.CodeValidation, details[0].Message, details...)
	}
	return apikit.Invalid(details...)
}

func tooLong(field string, limit int) apikit.Detail {
	return detail(field, "TOO_LONG", fmt.Sprintf("At most %d characters.", limit))
}

// validEmail is true when net/mail reads the whole trimmed text as one bare
// address, so "Name <a@b.c>" is refused. No further local-part rule is added.
func validEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s
}

type signUpBody struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// checkSignUp trims name and email in place and returns every problem. The
// limits are read off what was sent, before trimming: a value one character
// over is refused even when that character is a space.
func checkSignUp(in *signUpBody) []apikit.Detail {
	nameLen, emailLen := utf8.RuneCountInString(in.Name), utf8.RuneCountInString(in.Email)
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(in.Email)
	var out []apikit.Detail
	switch {
	case in.Name == "":
		out = append(out, detail("name", "REQUIRED", "Enter your name."))
	case nameLen > maxName:
		out = append(out, tooLong("name", maxName))
	}
	switch {
	case in.Email == "":
		out = append(out, detail("email", "REQUIRED", "Enter your email."))
	case emailLen > maxEmail:
		out = append(out, tooLong("email", maxEmail))
	case !validEmail(in.Email):
		out = append(out, detail("email", "INVALID_FORMAT", "Enter a valid email address."))
	}
	return append(out, checkPassword(in.Password, true)...)
}

// checkPassword: at least 8 characters (code points) when new, at most 72
// bytes always — the most bcrypt reads. A sign-in only needs it non-empty.
func checkPassword(p string, isNew bool) []apikit.Detail {
	switch {
	case p == "":
		return []apikit.Detail{detail("password", "REQUIRED", "Enter a password.")}
	case len(p) > password.MaxBytes:
		return []apikit.Detail{detail("password", "TOO_LONG", "At most 72 bytes.")}
	case isNew && utf8.RuneCountInString(p) < password.MinLength:
		return []apikit.Detail{detail("password", "TOO_SHORT", "At least 8 characters.")}
	}
	return nil
}

type signInBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// checkSignIn trims the email in place. A value no account has is not
// "invalid": only a blank or over-long one is refused here.
func checkSignIn(in *signInBody) []apikit.Detail {
	in.Email = strings.TrimSpace(in.Email)
	var out []apikit.Detail
	switch {
	case in.Email == "":
		out = append(out, detail("email", "REQUIRED", "Enter your email."))
	case utf8.RuneCountInString(in.Email) > maxEmail:
		out = append(out, tooLong("email", maxEmail))
	}
	return append(out, checkPassword(in.Password, false)...)
}
