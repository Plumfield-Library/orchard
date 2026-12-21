package auth

import (
	"fmt"
	"log/slog"

	"github.com/Plumfield-Library/orchard/internals/constants"

	gomail "gopkg.in/mail.v2"
)

func SendMagicLink(email string, URL string, cfg constants.Secrets) (bool, error) {
	// Create a new message
	message := gomail.NewMessage()

	// Set email headers

	message.SetHeader("From", constants.Get().LibraryEmail)
	message.SetHeader("To", email)
	message.SetHeader("Subject", "Log into the Plumfield Library Catalog")

	body := fmt.Sprintf("Use the link below to log into the Plumfield Library catalog\n%s", URL)

	// Set email body
	message.SetBody("text/plain", body)

	// Set up the SMTP dialer
	dialer := gomail.NewDialer("smtp.gmail.com", 465, constants.Get().LibraryEmail, cfg.GmailPassword.Reveal())

	// Send the email
	if err := dialer.DialAndSend(message); err != nil {
		slog.Error("mail error", "err", err)
		return false, err
	} else {
		return true, nil
	}
}
