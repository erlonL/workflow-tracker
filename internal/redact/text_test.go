package redact

import "testing"

func TestText(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"git clone https://user:pw@example.com/r.git", "git clone https://example.com/r.git"},
		{"curl -H 'Authorization: Bearer abcdef123456'", "curl -H 'Authorization: Bearer REDACTED'"},
		{"echo Bearer abcdefgh12345", "echo Bearer REDACTED"},
		{"API_KEY=sk-live-123 go test", "API_KEY=REDACTED go test"},
		{"export GITHUB_TOKEN='a b' && ls", "export GITHUB_TOKEN=REDACTED && ls"},
		{"git -c http.extraHeader=Basic-xyz push", "git -c http.extraHeader=REDACTED push"},
		{"key sk0123456789abcdefABCDEF0123456789zz end", "key REDACTED end"},
		{"commit 4a7c186d4a7c186d4a7c186d4a7c186d4a7c186d ok", "commit 4a7c186d4a7c186d4a7c186d4a7c186d4a7c186d ok"},
		{"session 3c8e881d-0b4a-4b6a-821c-70d217c86625 ok", "session 3c8e881d-0b4a-4b6a-821c-70d217c86625 ok"},
		{"plain text, nothing here", "plain text, nothing here"},
		// Regressions: secrets that used to leak.
		{"invalid key sk-ant-api03-aB3dE5gH7jK9mN1pQ3sT5vW7yZ0aB2cD4eF6gH8iJ0kL2mN4pQ6rS8tU0vW2xY4zA6bC8dE0fG2hI4jK6lM8nO0pQ2rS4tU6vW8xY0zA2bC4dE6fG8hI0jK2lM4nO6pQ8rS0tU2vW4xY6zA8bC0dE2fG4hI6jK8lM0nO2pQ4rS6tU8vW0xY2zA4bC6dE8fG0hI2jK4lM6nO8pQ0rS2tU4vW6xY8zAA rejected", "invalid key REDACTED rejected"},
		{"Authorization: ApiKey abcdef123456", "Authorization: REDACTED"},
		{`Authorization: Digest username="bob", response="deadbeef"`, "Authorization: REDACTED"},
		{"key AKIAIOSFODNN7EXAMPLE here", "key REDACTED here"},
		{"password: hunter2", "password: REDACTED"},
		{"mysql --password hunter2 db", "mysql --password REDACTED db"},
		{"-----BEGIN RSA PRIVATE KEY-----\nMIIE/ab+cd\n-----END RSA PRIVATE KEY-----\nafter", "REDACTED\nafter"},
		{"bearer authentication is standard", "bearer authentication is standard"},

		// Authorization header schemes and bare bearer or GitHub-style tokens.
		{"curl -H 'Authorization: Basic dXNlcjpwYXNz'", "curl -H 'Authorization: Basic REDACTED'"},
		{"Authorization: token ghp_16C7e42F292c6912E7710c838347Ae178B4a", "Authorization: token REDACTED"},
		{"authorization: abc123secret", "authorization: REDACTED"},
		{"use bearer eyJhbGciOi.payload.sig here", "use bearer REDACTED here"},
		{"pushed with ghp_16C7e42F292c6912E7710c838347Ae178B4a today", "pushed with REDACTED today"},

		// NAME=value assignments whose name contains a sensitive word.
		{"DB_PASSWORD=hunter2 ./run.sh", "DB_PASSWORD=REDACTED ./run.sh"},
		{"client_secret=abc123 curl", "client_secret=REDACTED curl"},
		{`PASSWD="x y" ls`, `PASSWD=REDACTED ls`},
		{"ANTHROPIC_API_KEY=sk-ant-api03-xyz claude", "ANTHROPIC_API_KEY=REDACTED claude"},

		// Git credential and http config values.
		{"git -c credential.helper=store fetch", "git -c credential.helper=REDACTED fetch"},

		// API-key shaped runs: length boundary, character classes, slug exemption.
		{"id AbCdEfGhIjKlMnOpQrStUvWxYz01234 ok", "id AbCdEfGhIjKlMnOpQrStUvWxYz01234 ok"},
		{"id AbCdEfGhIjKlMnOpQrStUvWxYz012345 ok", "id REDACTED ok"},
		{"id abcdefghijklmnopqrstuvwxyz0123456789 ok", "id abcdefghijklmnopqrstuvwxyz0123456789 ok"},
		{"id abcdefghijklmnopqrstuvwxyzABCDEFG ok", "id abcdefghijklmnopqrstuvwxyzABCDEFG ok"},
		{"id 4A7C186D4A7C186D4A7C186D4A7C186D4A7C186D ok", "id 4A7C186D4A7C186D4A7C186D4A7C186D4A7C186D ok"},
		{"id Ab12cdEF-34gh56IJ-78kl90mnOP12qr34 ok", "id REDACTED ok"},
		{"id Build-Run-Test-Ab12cdEF34gh56IJ78kl90 ok", "id Build-Run-Test-Ab12cdEF34gh56IJ78kl90 ok"},

		// URL userinfo is removed; an @ outside the authority is kept.
		{"git clone https://ghp_abc@github.com/x/y.git", "git clone https://github.com/x/y.git"},
		{"https://u:p@host:8443/x", "https://host:8443/x"},
		{"https://example.com/mail?to=a@b.com", "https://example.com/mail?to=REDACTED"},
		{"see https://example.com/a@b", "see https://example.com/a@b"},

		// Ordinary prose that mentions credential words without NAME=value or header syntax.
		{"Refactored the parser to handle nested blocks; tests pass in 3.2s.", "Refactored the parser to handle nested blocks; tests pass in 3.2s."},
		{"Rotate the secret key and password policy, then update the tokens.", "Rotate the secret key and password policy, then update the tokens."},
		{"authorization failed for the request", "authorization failed for the request"},
		{"use -c to set the config value", "use -c to set the config value"},
		{"The primary key is the id column.", "The primary key is the id column."},
	} {
		if got := Text(c.in); got != c.want {
			t.Errorf("Text(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestTextPersonal(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"mail bob.smith@example.co.uk now", "mail REDACTED now"},
		{"git clone git@github.com:o/r.git", "git clone git@github.com:o/r.git"},
		{"call +55 11 91234 5678 today", "call REDACTED today"},
		{"epoch 1733800000000 pid 12345 size 1048576", "epoch 1733800000000 pid 12345 size 1048576"},
		{"ssh 192.168.1.20 and 127.0.0.1", "ssh REDACTED and 127.0.0.1"},
		{"go 1.22.3 released", "go 1.22.3 released"},
		{"cd /home/alice/code/x && ls /Users/bob", "cd /home/<user>/code/x && ls /Users/<user>"},
		{`C:\Users\carol\file`, `C:\Users\<user>\file`},
		{"adb -s R58M12ABCDE shell", "adb -s REDACTED shell"},
		{"serial: R58M12ABCDE", "serial: REDACTED"},
		{"token ghp_16C7e42F292c6912E7710c838347Ae178B4a ok", "token REDACTED ok"},
		{"jwt eyJhbGciOiJIUzI1.eyJzdWIiOiIxMjM0NTY3.SflKxwRJSMeKKF2QT4 ok", "jwt REDACTED ok"},
	} {
		if got := Text(c.in); got != c.want {
			t.Errorf("Text(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSetLiterals(t *testing.T) {
	defer SetLiterals()
	SetLiterals("Jane Roe", "ab")
	for _, c := range []struct{ in, want string }{
		{"ask jane roe to review", "ask <name> to review"},
		{"Jane Roe's branch", "<name>'s branch"},
		{"JaneRoeX stays, ab stays", "JaneRoeX stays, ab stays"},
	} {
		if got := Text(c.in); got != c.want {
			t.Errorf("Text(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	SetLiterals()
	if got := Text("Jane Roe"); got != "Jane Roe" {
		t.Errorf("after reset: %q", got)
	}
}
