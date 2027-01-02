package notification

import (
	"fmt"
	"net/smtp"
)

const from = "no-reply@cxz-bank.local"

// Sender sends mail through an SMTP server.
type Sender struct{ addr string }

// NewSender returns a sender for the SMTP server at addr (host:port).
func NewSender(addr string) *Sender { return &Sender{addr: addr} }

// SendVerification mails the confirmation link to the address to.
// to must already be validated: it goes into a mail header.
func (s *Sender) SendVerification(to, link string) error {
	msg := fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: Confirm your email\r\n"+
		"Content-Type: text/plain; charset=utf-8\r\n"+
		"\r\n"+
		"Open the link to confirm your email:\r\n%s\r\n",
		from, to, link)

	if err := smtp.SendMail(s.addr, nil, from, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}
	return nil
}
