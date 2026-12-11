package redact

import (
	"regexp"
	"strings"
	"sync"
)

var (
	litMu sync.RWMutex
	lits  *regexp.Regexp
)

// SetLiterals sets names that Text replaces with "<name>" wherever they appear
// as whole words, ignoring case. Values shorter than 3 characters are
// ignored. Each call replaces the earlier list.
func SetLiterals(names ...string) {
	var parts []string
	for _, n := range names {
		if n = strings.TrimSpace(n); len(n) >= 3 {
			parts = append(parts, regexp.QuoteMeta(n))
		}
	}
	litMu.Lock()
	defer litMu.Unlock()
	lits = nil
	if len(parts) > 0 {
		lits = regexp.MustCompile(`(?i)(?:^|\b)(?:` + strings.Join(parts, "|") + `)(?:\b|$)`)
	}
}

var (
	authHeader   = regexp.MustCompile(`(?i)(authorization:[ \t]*)((?:[^\r\n'"]|"[^"\r\n]*")*)`)
	authKnown    = regexp.MustCompile(`(?i)^((?:bearer|basic|token)\s+)\S+`)
	bearerToken  = regexp.MustCompile(`(?i)(\bbearer\s+)([A-Za-z0-9._~+/=\-]{8,})`)
	passwordArg  = regexp.MustCompile(`(?i)(--?(?:password|passwd|pass)[ =]|\bpassword:[ \t]*)[^\s'"]+`)
	keyPrefixed  = regexp.MustCompile(`\bsk-[A-Za-z0-9_\-]{16,}|\b(?:AKIA|ASIA)[A-Z0-9]{16}\b`)
	extraSecrets = regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36,}\b|\bxox[abprs]-[A-Za-z0-9-]{10,}|\bAIza[0-9A-Za-z_\-]{35}\b|\beyJ[A-Za-z0-9_\-]{10,}\.[A-Za-z0-9_\-]{10,}\.[A-Za-z0-9_\-]{10,}`)
	email        = regexp.MustCompile(`(?i)\b([a-z0-9._%+\-]+)@[a-z0-9\-]+(?:\.[a-z0-9\-]+)*\.[a-z]{2,}\b`)
	phone        = regexp.MustCompile(`\+\d{1,3}[ .\-]?(?:\(\d{1,4}\)[ .\-]?)?\d{1,4}(?:[ .\-]\d{2,5}){2,4}\b`)
	ipv4         = regexp.MustCompile(`\b(?:(?:25[0-5]|2[0-4]\d|1?\d?\d)\.){3}(?:25[0-5]|2[0-4]\d|1?\d?\d)\b`)
	homePath     = regexp.MustCompile(`(/home/|/Users/)[^/\s'"]+`)
	winHome      = regexp.MustCompile(`(?i)(C:\\Users\\)[^\\\s'"]+`)
	serialArg    = regexp.MustCompile(`(?i)(\bserial(?:[ _-]?(?:no|number))?\s*[:=]\s*)[^\s'"]+|(\badb\s+-s\s+)\S+`)
	privateKey   = regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?(?:-----END [A-Z ]*PRIVATE KEY-----|$)`)
	secretAssign = regexp.MustCompile(`(?i)\b([A-Z0-9_]*(?:TOKEN|SECRET|PASSWORD|PASSWD|KEY)[A-Z0-9_]*)=("[^"]*"|'[^']*'|\S+)`)
	gitConfigArg = regexp.MustCompile(`(?i)(-c\s*(?:http|credential)\.[^\s=]*=)\S+`)
	longToken    = regexp.MustCompile(`[A-Za-z0-9_\-]{32,}`)
	pureHex      = regexp.MustCompile(`^[0-9a-fA-F]+$`)
	uuidLike     = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// Text returns s with credentials removed. It is for free text such as
// prompts, replies, shell commands and error output, where Argv does not
// apply. It removes URL userinfo, Authorization and Bearer values, values of
// NAME=value assignments whose name contains TOKEN, SECRET, PASSWORD, PASSWD
// or KEY, values of "-c http.*=" and "-c credential.*=", and any 32+ character
// run of letters, digits, "_" and "-" that has an uppercase letter, a lowercase
// letter and a digit (API-key shaped), unless it has three or more hyphens. Git
// hashes (pure hex) and UUIDs are kept.
func Text(s string) string {
	s = stripURLUserinfo(s)
	s = privateKey.ReplaceAllString(s, redacted)
	s = authHeader.ReplaceAllStringFunc(s, func(m string) string {
		sub := authHeader.FindStringSubmatch(m)
		if k := authKnown.FindStringSubmatch(sub[2]); k != nil {
			// Keep the scheme and one value; text after it is not part of it.
			return sub[1] + k[1] + redacted + sub[2][len(k[0]):]
		}
		if sub[2] == "" {
			return m
		}
		return sub[1] + redacted
	})
	s = bearerToken.ReplaceAllStringFunc(s, func(m string) string {
		sub := bearerToken.FindStringSubmatch(m)
		// Real tokens have a digit or a separator; plain words do not.
		if strings.IndexFunc(sub[2], func(r rune) bool { return r < 'A' || (r > 'Z' && r < 'a') || r > 'z' }) < 0 {
			return m
		}
		return sub[1] + redacted
	})
	s = passwordArg.ReplaceAllString(s, "${1}"+redacted)
	s = keyPrefixed.ReplaceAllString(s, redacted)
	s = extraSecrets.ReplaceAllString(s, redacted)
	s = secretAssign.ReplaceAllString(s, "${1}="+redacted)
	s = gitConfigArg.ReplaceAllString(s, "${1}"+redacted)
	s = personal(s)
	return longRuns(s)
}

// personal removes personal details: emails (except "git@" remotes), phone
// numbers in international form, IPv4 addresses (except loopback and
// 0.0.0.0), the user name in home directory paths, and device serial numbers.
func personal(s string) string {
	s = email.ReplaceAllStringFunc(s, func(m string) string {
		if strings.EqualFold(m[:strings.IndexByte(m, '@')], "git") {
			return m
		}
		return redacted
	})
	s = phone.ReplaceAllString(s, redacted)
	s = ipv4.ReplaceAllStringFunc(s, func(m string) string {
		if strings.HasPrefix(m, "127.") || m == "0.0.0.0" {
			return m
		}
		return redacted
	})
	s = homePath.ReplaceAllString(s, "${1}<user>")
	s = winHome.ReplaceAllString(s, "${1}<user>")
	litMu.RLock()
	l := lits
	litMu.RUnlock()
	if l != nil {
		s = l.ReplaceAllString(s, "<name>")
	}
	s = serialArg.ReplaceAllStringFunc(s, func(m string) string {
		sub := serialArg.FindStringSubmatch(m)
		return sub[1] + sub[2] + redacted
	})
	return s
}

// longRuns removes API-key shaped runs; see Text.
func longRuns(s string) string {
	return longToken.ReplaceAllStringFunc(s, func(tok string) string {
		// Many hyphens mean a slug such as a project directory name.
		if pureHex.MatchString(tok) || uuidLike.MatchString(tok) || strings.Count(tok, "-") >= 3 {
			return tok
		}
		var upper, lower, digit bool
		for _, r := range tok {
			switch {
			case r >= 'A' && r <= 'Z':
				upper = true
			case r >= 'a' && r <= 'z':
				lower = true
			case r >= '0' && r <= '9':
				digit = true
			}
		}
		if upper && lower && digit {
			return redacted
		}
		return tok
	})
}
