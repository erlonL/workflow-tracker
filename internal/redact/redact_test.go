package redact

import (
	"reflect"
	"testing"
)

func TestArgv(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		// Rule 1: URL credentials.
		{
			name: "url user and password in positional arg",
			in:   []string{"push", "https://u:p@host/r.git"},
			want: []string{"push", "https://host/r.git"},
		},
		{
			name: "url token as userinfo",
			in:   []string{"fetch", "https://TOKEN@host/x"},
			want: []string{"fetch", "https://host/x"},
		},
		{
			name: "url credentials inside config value",
			in:   []string{"-c", "remote.origin.url=https://u:p@h/r"},
			want: []string{"-c", "remote.origin.url=https://h/r"},
		},
		{
			name: "url credentials inside joined config value",
			in:   []string{"-cremote.origin.url=https://u:p@h/r"},
			want: []string{"-cremote.origin.url=https://h/r"},
		},
		{
			name: "multiple urls in one argument",
			in:   []string{"https://a:b@h1/x and http://c@h2/y"},
			want: []string{"https://h1/x and http://h2/y"},
		},
		{
			name: "url without credentials unchanged",
			in:   []string{"clone", "https://host/path/repo.git"},
			want: []string{"clone", "https://host/path/repo.git"},
		},
		{
			name: "at sign in query is not userinfo",
			in:   []string{"https://host/x?email=a@b"},
			want: []string{"https://host/x?email=a@b"},
		},
		{
			name: "scp style url unchanged",
			in:   []string{"push", "git@host:path/r.git"},
			want: []string{"push", "git@host:path/r.git"},
		},
		// Rule 2: -c config values, both forms.
		{
			name: "config header two-arg form",
			in:   []string{"-c", "http.extraHeader=Authorization: Bearer x", "push"},
			want: []string{"-c", "http.extraHeader=REDACTED", "push"},
		},
		{
			name: "config header joined form",
			in:   []string{"-chttp.extraHeader=Authorization: Bearer x"},
			want: []string{"-chttp.extraHeader=REDACTED"},
		},
		{
			name: "credential helper two-arg form",
			in:   []string{"-c", "credential.helper=store"},
			want: []string{"-c", "credential.helper=REDACTED"},
		},
		{
			name: "credential helper joined form",
			in:   []string{"-ccredential.helper=store"},
			want: []string{"-ccredential.helper=REDACTED"},
		},
		{
			name: "config key case insensitive",
			in:   []string{"-c", "HTTP.ExtraHeader=Authorization: x", "-cCredential.Helper=store"},
			want: []string{"-c", "HTTP.ExtraHeader=REDACTED", "-cCredential.Helper=REDACTED"},
		},
		{
			name: "config key without equals unchanged",
			in:   []string{"-c", "http.sslVerify"},
			want: []string{"-c", "http.sslVerify"},
		},
		{
			name: "non matching config key unchanged",
			in:   []string{"-c", "user.name=x", "-cuser.email=a@b.c"},
			want: []string{"-c", "user.name=x", "-cuser.email=a@b.c"},
		},
		{
			name: "key that only contains http is not sensitive",
			in:   []string{"-c", "myhttp.value=keep"},
			want: []string{"-c", "myhttp.value=keep"},
		},
		// Rule 3: --config-env, both forms.
		{
			name: "config env two-arg form",
			in:   []string{"--config-env", "http.extraHeader=GIT_HEADER", "push"},
			want: []string{"--config-env", "http.extraHeader=REDACTED", "push"},
		},
		{
			name: "config env equals form",
			in:   []string{"--config-env=credential.helper=GIT_HELPER"},
			want: []string{"--config-env=credential.helper=REDACTED"},
		},
		{
			name: "config env key case insensitive",
			in:   []string{"--config-env=HTTP.Extra=TOKEN_VAR", "--config-env", "Credential.Helper=H"},
			want: []string{"--config-env=HTTP.Extra=REDACTED", "--config-env", "Credential.Helper=REDACTED"},
		},
		{
			name: "config env non matching key unchanged",
			in:   []string{"--config-env=user.name=GIT_NAME", "--config-env", "core.editor=VIM"},
			want: []string{"--config-env=user.name=GIT_NAME", "--config-env", "core.editor=VIM"},
		},
		// Rule 4: --config (git clone), both forms.
		{
			name: "clone config two-arg form",
			in:   []string{"git", "clone", "--config", "http.extraHeader=Authorization: Bearer x", "https://host/r.git"},
			want: []string{"git", "clone", "--config", "http.extraHeader=REDACTED", "https://host/r.git"},
		},
		{
			name: "clone config equals form",
			in:   []string{"git", "clone", "--config=Credential.Helper=store", "https://host/r.git"},
			want: []string{"git", "clone", "--config=Credential.Helper=REDACTED", "https://host/r.git"},
		},
		{
			name: "clone config non matching key keeps url stripping",
			in:   []string{"git", "clone", "--config", "remote.origin.url=https://u:p@h/r", "--config=core.autocrlf=input"},
			want: []string{"git", "clone", "--config", "remote.origin.url=https://h/r", "--config=core.autocrlf=input"},
		},
		// Rule 5: values set with git config.
		{
			name: "git config extra header value",
			in:   []string{"git", "config", "--global", "http.https://x.extraheader", "AUTHORIZATION: bearer abc"},
			want: []string{"git", "config", "--global", "http.https://x.extraheader", "REDACTED"},
		},
		{
			name: "git config add credential helper",
			in:   []string{"git", "config", "--add", "credential.helper", "store"},
			want: []string{"git", "config", "--add", "credential.helper", "REDACTED"},
		},
		{
			name: "git config set subcommand and case insensitive key",
			in:   []string{"git", "config", "set", "HTTP.ExtraHeader", "token"},
			want: []string{"git", "config", "set", "HTTP.ExtraHeader", "REDACTED"},
		},
		{
			name: "git config after global options",
			in:   []string{"/usr/bin/git", "-C", "/r", "-c", "core.pager=cat", "--git-dir=/r/.git", "config", "credential.helper", "store"},
			want: []string{"/usr/bin/git", "-C", "/r", "-c", "core.pager=cat", "--git-dir=/r/.git", "config", "credential.helper", "REDACTED"},
		},
		{
			name: "git config without program name",
			in:   []string{"config", "http.proxy", "http://u:p@proxy:8080"},
			want: []string{"config", "http.proxy", "REDACTED"},
		},
		{
			name: "git config get without value unchanged",
			in:   []string{"git", "config", "--get", "http.proxy"},
			want: []string{"git", "config", "--get", "http.proxy"},
		},
		{
			name: "git config non matching key unchanged",
			in:   []string{"git", "config", "--global", "user.name", "x"},
			want: []string{"git", "config", "--global", "user.name", "x"},
		},
		{
			name: "git config file option value is not a key",
			in:   []string{"git", "config", "--file", "http.conf", "user.name", "x"},
			want: []string{"git", "config", "--file", "http.conf", "user.name", "x"},
		},
		{
			name: "sensitive key outside git config unchanged",
			in:   []string{"git", "log", "http.proxy", "value"},
			want: []string{"git", "log", "http.proxy", "value"},
		},
		{
			name: "config as value of a global option is not the subcommand",
			in:   []string{"git", "-C", "config", "http.proxy", "value"},
			want: []string{"git", "-C", "config", "http.proxy", "value"},
		},
		{
			name: "config as a later argument is not the subcommand",
			in:   []string{"git", "help", "config", "http.proxy", "value"},
			want: []string{"git", "help", "config", "http.proxy", "value"},
		},
		// Edge cases: flags without values, and arguments unrelated to rules.
		{
			name: "trailing config flag without value",
			in:   []string{"status", "-c"},
			want: []string{"status", "-c"},
		},
		{
			name: "trailing config env flag without value",
			in:   []string{"--config-env"},
			want: []string{"--config-env"},
		},
		{
			name: "trailing clone config flag without value",
			in:   []string{"git", "clone", "--config"},
			want: []string{"git", "clone", "--config"},
		},
		{
			name: "empty argv",
			in:   []string{},
			want: []string{},
		},
		{
			name: "nil argv",
			in:   nil,
			want: nil,
		},
		{
			name: "example from the spec",
			in:   []string{"git", "-c", "http.extraHeader=Authorization: Bearer x", "push", "https://u:p@host/r.git"},
			want: []string{"git", "-c", "http.extraHeader=REDACTED", "push", "https://host/r.git"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Argv(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Argv(%q)\n got %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestArgvDoesNotModifyInput(t *testing.T) {
	in := []string{"-c", "http.extraHeader=Authorization: Bearer x", "push", "https://u:p@host/r.git", "--config-env=credential.helper=H"}
	orig := append([]string(nil), in...)

	got := Argv(in)

	if !reflect.DeepEqual(in, orig) {
		t.Fatalf("input modified:\n got %q\nwant %q", in, orig)
	}
	if reflect.DeepEqual(got, in) {
		t.Fatalf("expected redacted output, got input unchanged: %q", got)
	}
	got[0] = "mutated"
	if in[0] != "-c" {
		t.Fatalf("output shares backing array with input")
	}
}
