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
