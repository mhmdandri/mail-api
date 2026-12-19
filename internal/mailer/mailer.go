package mailer

import (
	"crypto/tls"
	"fmt"
	"strings"

	"mail-api/internal/config"

	"gopkg.in/gomail.v2"
)

type Mailer struct {
	dialer    *gomail.Dialer
	fromEmail string
	fromName  string
}

func New(cfg *config.Config) *Mailer {
	dialer := gomail.NewDialer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass)

	// Ensure STARTTLS uses modern TLS and matches the iCloud SMTP host name
	dialer.TLSConfig = &tls.Config{
		ServerName: cfg.SMTPHost,
		MinVersion: tls.VersionTLS12,
	}

	return &Mailer{
		dialer:    dialer,
		fromEmail: cfg.FromEmail,
		fromName:  cfg.FromName,
	}
}

// Send sends an email with optional text and/or HTML parts using the default configured sender.
func (m *Mailer) Send(to, subject, text, html string, attachments []string) error {
	return m.SendWithFrom(to, subject, text, html, "", "", attachments)
}

// SendWithFrom sends an email with optional per-request sender overrides.
func (m *Mailer) SendWithFrom(to, subject, text, html, fromEmail, fromName string, attachments []string) error {
	msg, err := m.buildMessage(to, subject, text, html, fromEmail, fromName, attachments)
	if err != nil {
		return err
	}

	if err := m.dialer.DialAndSend(msg); err != nil {
		return fmt.Errorf("kegagalan pengiriman SMTP: %w", err)
	}

	return nil
}

func (m *Mailer) buildMessage(to, subject, text, html, fromEmail, fromName string, attachments []string) (*gomail.Message, error) {
	msg := gomail.NewMessage()

	effectiveFromEmail := strings.TrimSpace(fromEmail)
	if effectiveFromEmail == "" {
		effectiveFromEmail = m.fromEmail
	}
	effectiveFromName := strings.TrimSpace(fromName)
	if effectiveFromName == "" {
		effectiveFromName = m.fromName
	}

	// Format Sender / From header: "From Name" <from@domain.com>
	if effectiveFromName != "" {
		msg.SetAddressHeader("From", effectiveFromEmail, effectiveFromName)
	} else {
		msg.SetHeader("From", effectiveFromEmail)
	}

	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)

	// Multipart MIME handling
	switch {
	case text != "" && html != "":
		// Multipart alternative: Plaintext body + HTML alternative
		msg.SetBody("text/plain", text)
		msg.AddAlternative("text/html", html)
	case html != "":
		msg.SetBody("text/html", html)
	case text != "":
		msg.SetBody("text/plain", text)
	default:
		return nil, fmt.Errorf("pesan email harus memiliki setidaknya konten 'text' atau 'html'")
	}

	// Add attachments
	for _, file := range attachments {
		msg.Attach(file)
	}

	return msg, nil
}
