package mailer

import (
	"bytes"
	"strings"
	"testing"

	"mail-api/internal/config"
)

func TestBuildMessageFromOverride(t *testing.T) {
	cfg := &config.Config{
		SMTPHost:  "smtp.mail.me.com",
		SMTPPort:  587,
		SMTPUser:  "user@icloud.com",
		SMTPPass:  "pass",
		FromEmail: "no-reply@weddingofandricica.me",
		FromName:  "Andri & Cica",
	}
	m := New(cfg)

	// Default sender
	msgDefault, err := m.buildMessage("to@example.com", "Subj", "Hi", "", "", "", nil)
	if err != nil {
		t.Fatalf("buildMessage default error: %v", err)
	}
	var bufDefault bytes.Buffer
	if _, err := msgDefault.WriteTo(&bufDefault); err != nil {
		t.Fatalf("WriteTo error: %v", err)
	}
	rawDefault := bufDefault.String()
	if !strings.Contains(rawDefault, "no-reply@weddingofandricica.me") || !strings.Contains(rawDefault, "Andri & Cica") {
		t.Fatalf("expected default sender in From header, got:\n%s", rawDefault)
	}

	// Overridden sender
	msgOverride, err := m.buildMessage("to@example.com", "Subj", "Hi", "<p>Hi</p>", "no-reply@mohaproject.tech", "CatatUangku", nil)
	if err != nil {
		t.Fatalf("buildMessage override error: %v", err)
	}
	var bufOverride bytes.Buffer
	if _, err := msgOverride.WriteTo(&bufOverride); err != nil {
		t.Fatalf("WriteTo error: %v", err)
	}
	rawOverride := bufOverride.String()
	if !strings.Contains(rawOverride, "no-reply@mohaproject.tech") || !strings.Contains(rawOverride, "CatatUangku") {
		t.Fatalf("expected overridden sender in From header, got:\n%s", rawOverride)
	}
	if strings.Contains(rawOverride, "no-reply@weddingofandricica.me") {
		t.Fatalf("did not expect default email when overridden, got:\n%s", rawOverride)
	}
}
