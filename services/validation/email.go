package validation

import "net/mail"

type EmailValidator struct {
}

func (v *EmailValidator) ValidateEmail(email string) error {
	_, err := mail.ParseAddress(email)
	return err
}
