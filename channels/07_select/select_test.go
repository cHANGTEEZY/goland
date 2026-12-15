package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestLogMessagesLogsEmailAndSms(t *testing.T) {
	chEmails := make(chan string, 1)
	chSms := make(chan string, 1)

	chEmails <- "hello@example.com"
	chSms <- "hi there"
	close(chEmails)
	close(chSms)

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	logMessages(chEmails, chSms)

	w.Close()
	os.Stdout = oldStdout

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("failed to read output: %v", err)
	}

	got := string(out)
	if !strings.Contains(got, "Email: hello@example.com") {
		t.Errorf("expected email to be logged, got %q", got)
	}
	if !strings.Contains(got, "SMS: hi there") {
		t.Errorf("expected sms to be logged, got %q", got)
	}
}
