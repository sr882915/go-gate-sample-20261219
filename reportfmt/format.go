// Package reportfmt formats ordinary report fields. The application owns
// routing, authorization, storage and presentation.
package reportfmt

import (
	"regexp"
	"strings"
	"unicode"
)

type display func(string) string
type entry struct {
	kind string
	fn   display
}

var fields = map[string]entry{"plain": {"plain", func(s string) string { return s }}}

func register(name, kind string, fn display) {
	if _, ok := fields[name]; ok {
		panic("duplicate report format")
	}
	fields[name] = entry{kind, fn}
}

var integer = regexp.MustCompile(`^-?(0|[1-9][0-9]{0,17})$`)
var label = regexp.MustCompile(`^[a-zA-Z][a-zA-Z_ -]{0,119}$`)
var mixed = regexp.MustCompile(`[a-z][A-Z]`)
var upperPair = regexp.MustCompile(`[A-Z][A-Z]`)
var adjacent = regexp.MustCompile(`[- _][- _]`)

// Apply returns the display text and an HTTP-compatible status for the host.
// This intentionally small input contract covers simple report data.
func Apply(name, s string) (string, int) {
	e, ok := fields[name]
	if !ok {
		return "", 404
	}
	if s == "" || len(s) > 120 {
		return "", 400
	}
	switch e.kind {
	case "plain":
	case "integer", "natural":
		if !integer.MatchString(s) || s == "-0" || e.kind == "natural" && s[0] == '-' {
			return "", 400
		}
	case "title", "label", "identifier":
		if !label.MatchString(s) || strings.Trim(s, "-_ ") != s || adjacent.MatchString(s) || upperPair.MatchString(s) {
			return "", 400
		}
		if e.kind == "title" && (mixed.MatchString(s) || strings.Contains(s, "_")) {
			return "", 400
		}
		if e.kind == "identifier" && strings.ContainsAny(s, "_ -") {
			return "", 400
		}
	default:
		return "", 400
	}
	out := e.fn(s)
	if out == "" {
		return "", 400
	}
	return out, 200
}

// Pure display operations, with no I/O or callbacks.
func lower(s string) string { return strings.ToLower(s) }
func upper(s string) string { return strings.ToUpper(s) }
func first(s string) string {
	if s == "" {
		return s
	}
	return upper(s[:1]) + s[1:]
}
func unfirst(s string) string {
	if s == "" {
		return s
	}
	return lower(s[:1]) + s[1:]
}
func split(s string) string {
	var b strings.Builder
	for i, c := range s {
		if i > 0 && unicode.IsUpper(c) && unicode.IsLower(rune(s[i-1])) {
			b.WriteByte(' ')
		}
		if c == '-' || c == '_' {
			c = ' '
		}
		b.WriteRune(c)
	}
	return b.String()
}
func title(s string) string {
	start := true
	return strings.Map(func(r rune) rune {
		if start {
			r = unicode.ToUpper(r)
		}
		start = r == ' ' || r == '-'
		return r
	}, s)
}
func dash(s string) string    { return strings.ReplaceAll(s, " ", "-") }
func snake(s string) string   { return strings.ReplaceAll(s, " ", "_") }
func compact(s string) string { return strings.ReplaceAll(s, " ", "") }
func group(s string) string {
	if !integer.MatchString(s) {
		return s
	}
	sign := ""
	if s[0] == '-' {
		sign = "-"
		s = s[1:]
	}
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return sign + s
}
func suffix(s string) string {
	if !integer.MatchString(s) {
		return ""
	}
	for _, x := range []string{"11", "12", "13"} {
		if strings.HasSuffix(s, x) {
			return "th"
		}
	}
	switch s[len(s)-1] {
	case '1':
		return "st"
	case '2':
		return "nd"
	case '3':
		return "rd"
	}
	return "th"
}
