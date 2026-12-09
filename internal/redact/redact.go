// Package redact removes credentials from git command arguments before they
// are stored.
package redact

import (
	"path/filepath"
	"regexp"
	"strings"
)

// redacted replaces the value of a sensitive config entry.
const redacted = "REDACTED"

// urlUserinfo matches a scheme-qualified URL's userinfo ("user:pass@" or
// "token@") directly after "scheme://". The userinfo cannot span a path,
// query, fragment, or whitespace, so URLs without credentials are untouched.
var urlUserinfo = regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.\-]*://)[^/?#@\s]*@`)

// Argv returns a copy of argv with credentials removed. Every argument is
// scanned, not only git's global options, so the input is never modified.
//
//   - URL userinfo is removed wherever a scheme://userinfo@host URL appears.
//   - "-c key=value" and "-c<key>=<value>" values are replaced with REDACTED
//     when key starts with "http." or "credential." (case-insensitive).
//   - "--config-env key=envvar" and "--config-env=key=envvar" values are
//     replaced with REDACTED under the same key rule, as are "--config
//     key=value" and "--config=key=value" (git clone).
//   - When the git subcommand is "config", the argument after a sensitive
//     key ("git config --add credential.helper store") is replaced with
//     REDACTED. argv may start with the program name ("git").
func Argv(argv []string) []string {
	if argv == nil {
		return nil
	}
	out := make([]string, len(argv))
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		switch {
		case a == "-c" && i+1 < len(argv):
			i++
			out[i-1] = a
			out[i] = redactKeyValue(argv[i])
		case (a == "--config-env" || a == "--config") && i+1 < len(argv):
			i++
			out[i-1] = a
			out[i] = redactKeyValue(argv[i])
		case strings.HasPrefix(a, "--config-env="):
			out[i] = "--config-env=" + redactKeyValue(strings.TrimPrefix(a, "--config-env="))
		case strings.HasPrefix(a, "--config="):
			out[i] = "--config=" + redactKeyValue(strings.TrimPrefix(a, "--config="))
		case strings.HasPrefix(a, "-c") && len(a) > 2:
			out[i] = "-c" + redactKeyValue(a[2:])
		default:
			out[i] = stripURLUserinfo(a)
		}
	}
	if sub := subcommand(argv); sub >= 0 && argv[sub] == "config" {
		redactConfigValues(argv[sub+1:], out[sub+1:])
	}
	return out
}

// subcommand returns the index of the first argument after git's global
// options, or -1 if there is none.
func subcommand(argv []string) int {
	i := 0
	if len(argv) > 0 && filepath.Base(argv[0]) == "git" {
		i = 1
	}
	for ; i < len(argv); i++ {
		switch a := argv[i]; a {
		case "-C", "-c", "--config-env", "--git-dir", "--work-tree", "--namespace", "--super-prefix", "--attr-source":
			i++ // the option's value
		default:
			if !strings.HasPrefix(a, "-") {
				return i
			}
		}
	}
	return -1
}

// redactConfigValues replaces, in out, the argument that follows a sensitive
// key in the arguments of "git config".
func redactConfigValues(args, out []string) {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "-f", "--file", "--blob", "--type", "--default", "--comment":
			i++ // the option's value is not a key
		default:
			if !strings.HasPrefix(a, "-") && isSensitiveKey(a) && i+1 < len(args) {
				i++
				out[i] = redacted
			}
		}
	}
}

// redactKeyValue handles a "key=value" string. Sensitive keys have their
// value replaced; other strings only have URL userinfo removed.
func redactKeyValue(s string) string {
	key, _, found := strings.Cut(s, "=")
	if found && isSensitiveKey(key) {
		return key + "=" + redacted
	}
	return stripURLUserinfo(s)
}

func isSensitiveKey(key string) bool {
	k := strings.ToLower(key)
	return strings.HasPrefix(k, "http.") || strings.HasPrefix(k, "credential.")
}

func stripURLUserinfo(s string) string {
	return urlUserinfo.ReplaceAllString(s, "$1")
}
