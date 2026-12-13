package mails

import (
	"context"
	"strings"
	"testing"
)

func TestSMTPHelpersAndEmptyHostRejection(t *testing.T) {
	if normalizePort(0) != 587 || normalizePort(465) != 465 {
		t.Fatal("normalizePort unexpected result")
	}
	if normalizeEncryption("SSL") != "ssl" || normalizeEncryption("none") != "none" || normalizeEncryption("") != "tls" {
		t.Fatal("normalizeEncryption unexpected result")
	}

	_, err := TestSMTPConnection(context.Background(), SMTPConfig{})
	if err == nil || !strings.Contains(err.Error(), "host") {
		t.Fatalf("expected host required error, got %v", err)
	}
}
