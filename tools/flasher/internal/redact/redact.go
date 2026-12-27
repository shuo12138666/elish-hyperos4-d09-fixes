package redact

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

var (
	reWinUserPath = regexp.MustCompile(`(?i)([A-Za-z]:[\\/]+Users[\\/]+)([^\\/:\r\n"'\s]+)`)
	reMacAddr     = regexp.MustCompile(`(?i)\b([0-9a-f]{2}:){5}[0-9a-f]{2}\b`)
	rePropSerial  = regexp.MustCompile(`(?i)((?:ro\.(?:boot\.)?serialno|serialno|serial)\s*[:=]\s*\[?)([A-Za-z0-9]{6,32})(\]?)`)
	reImeiIccid   = regexp.MustCompile(`(?i)((?:imei|iccid|meid)\s*[:=]\s*\[?)([0-9]{14,22})(\]?)`)
)

// Redactor scrubs personal Windows usernames, home paths, device serials, MACs, and IMEIs.
type Redactor struct {
	mu       sync.RWMutex
	username string
	homeDir  string
	serials  map[string]struct{}
}

func New() *Redactor {
	home, _ := os.UserHomeDir()
	user := strings.TrimSpace(os.Getenv("USERNAME"))
	if user == "" && home != "" {
		user = filepath.Base(home)
	}
	return &Redactor{
		username: user,
		homeDir:  home,
		serials:  make(map[string]struct{}),
	}
}

func (r *Redactor) RegisterSerial(serial string) {
	s := strings.TrimSpace(serial)
	if len(s) < 4 {
		return
	}
	r.mu.Lock()
	r.serials[s] = struct{}{}
	r.mu.Unlock()
}

func (r *Redactor) Scrub(input string) string {
	if input == "" {
		return ""
	}
	out := input

	r.mu.RLock()
	home := r.homeDir
	user := r.username
	serials := make([]string, 0, len(r.serials))
	for s := range r.serials {
		serials = append(serials, s)
	}
	r.mu.RUnlock()

	if home != "" {
		out = replaceCaseInsensitive(out, home, `<USER_HOME>`)
		out = replaceCaseInsensitive(out, strings.ReplaceAll(home, `\`, `/`), `<USER_HOME>`)
	}
	out = reWinUserPath.ReplaceAllString(out, `${1}<USER>`)
	if len(user) >= 3 {
		out = replaceCaseInsensitive(out, user, `<USER>`)
	}
	for _, s := range serials {
		out = replaceCaseInsensitive(out, s, `<DEVICE_SERIAL>`)
	}
	out = rePropSerial.ReplaceAllString(out, `${1}<DEVICE_SERIAL>${3}`)
	out = reMacAddr.ReplaceAllString(out, `<MAC_REDACTED>`)
	out = reImeiIccid.ReplaceAllString(out, `${1}<ID_REDACTED>${3}`)
	return out
}

func replaceCaseInsensitive(src, needle, repl string) string {
	if needle == "" {
		return src
	}
	lowerSrc := strings.ToLower(src)
	lowerNeedle := strings.ToLower(needle)
	if !strings.Contains(lowerSrc, lowerNeedle) {
		return src
	}
	var b strings.Builder
	b.Grow(len(src))
	i := 0
	nLen := len(lowerNeedle)
	for {
		idx := strings.Index(lowerSrc[i:], lowerNeedle)
		if idx < 0 {
			b.WriteString(src[i:])
			break
		}
		b.WriteString(src[i : i+idx])
		b.WriteString(repl)
		i += idx + nLen
	}
	return b.String()
}
