package checks

import (
	"strings"
	"testing"
)

func TestRedactSecret(t *testing.T) {
	tests := []struct {
		name   string
		secret string
		want   string
	}{
		{"stripe live key", "sk_" + "live_" + "51AbCdEfGhIjKlMnOpQrStUvWxYz", "sk_live_[REDACTED]"},
		{"github pat", "ghp" + "_" + "1234567890abcdefghijklmnopqrstuvwxyz", "ghp_[REDACTED]"},
		{"aws access key", "AKIA" + "IOSFODNN7EXAMPLE", "AKIA[REDACTED]"},
		{"slack bot token", "xoxb" + "-" + "1234567890-abcdef123456", "xoxb-[REDACTED]"},
		{"anthropic key", "sk-ant" + "-" + "api03-verysecretvalue", "sk-ant-[REDACTED]"},
		{"openai key", "sk" + "-" + "1234567890abcdefghijklmnop", "sk-[REDACTED]"},
		{"raw password", "SuperSecretPass!2026", "[REDACTED]"},
		{"empty", "   ", "[REDACTED]"},
	}

	for _, tc := range tests {
		got := RedactSecret(tc.secret)
		if got != tc.want {
			t.Errorf("%s: RedactSecret(%q) = %q, want %q", tc.name, tc.secret, got, tc.want)
		}
		if tc.secret != "" && strings.TrimSpace(tc.secret) != "" && strings.Contains(got, strings.TrimSpace(tc.secret)) {
			t.Errorf("%s: raw secret leaked in output %q", tc.name, got)
		}
	}
}

func TestRedactConnectionString(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		rawVal string
		want   string
	}{
		{
			name:   "postgres url with at-sign in password",
			input:  `dsn := "` + "postgres" + `://admin:` + "S3cr3tP@ss!" + `@db.internal:5432/prod"`,
			rawVal: "S3cr3tP@ss!",
			want:   `dsn := "` + "postgres" + `://admin:[REDACTED]@db.internal:5432/prod"`,
		},
		{
			name:   "simple postgres url",
			input:  "postgres" + `://appuser:` + "MyDbPass99" + `@localhost:5432/app?sslmode=require`,
			rawVal: "MyDbPass99",
			want:   "postgres" + `://appuser:[REDACTED]@localhost:5432/app?sslmode=require`,
		},
		{
			name:   "mongodb srv",
			input:  "mongodb+srv" + `://root:` + "TopSecret123" + `@cluster0.example.net/mydb`,
			rawVal: "TopSecret123",
			want:   "mongodb+srv" + `://root:[REDACTED]@cluster0.example.net/mydb`,
		},
		{
			name:   "smtp url",
			input:  "smtp" + `://mailer:` + "MailPass42" + `@smtp.example.com:587`,
			rawVal: "MailPass42",
			want:   "smtp" + `://mailer:[REDACTED]@smtp.example.com:587`,
		},
	}

	for _, tc := range tests {
		got := RedactConnectionString(tc.input)
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
		if strings.Contains(got, tc.rawVal) {
			t.Errorf("%s: raw password %q leaked in %q", tc.name, tc.rawVal, got)
		}
	}
}

func TestRedactLineValueAndPrivateKey(t *testing.T) {
	rawToken := "sk_" + "live_" + "9876543210abcdefghijklmnop"
	prefix := "    api" + "Key := \""
	line := prefix + rawToken + `"   `
	got := RedactLineValue(line, rawToken)
	want := "api" + `Key := "sk_live_[REDACTED]"`
	if got != want {
		t.Errorf("RedactLineValue = %q, want %q", got, want)
	}
	if strings.Contains(got, rawToken) {
		t.Errorf("raw token leaked in %q", got)
	}

	pkHeader := "-----BEGIN RSA " + "PRIVATE KEY-----"
	pk := RedactPrivateKeyLine(pkHeader + " MIIEowIBAAKCAQEA...")
	if pk != pkHeader+" [REDACTED]" {
		t.Errorf("RedactPrivateKeyLine = %q", pk)
	}
	if strings.Contains(pk, "MIIEowIBAAKCAQEA") {
		t.Errorf("private key material leaked in %q", pk)
	}
}
