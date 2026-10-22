package mailer

import "testing"

func TestFormatMessage(t *testing.T) {
	got := formatMessage("Convene <noreply@example.com>", Message{
		To:      "ada@example.com",
		Subject: "Reset your Convene password",
		Body:    "token line\nsecond",
	})
	for _, want := range []string{
		"From: Convene <noreply@example.com>\r\n",
		"To: ada@example.com\r\n",
		"Subject: Reset your Convene password\r\n",
		"\r\n\r\ntoken line\r\nsecond",
	} {
		if !stringsContains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}

func stringsContains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || (len(s) > 0 && contains(s, sub)))
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
