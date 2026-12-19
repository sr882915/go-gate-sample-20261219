// Business display rules shared by the verifier and the application's reportfmt package.
// These pure functions consume a single value. They never interpret remote code.
package reportfmt

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type layout struct {
	Family, First, Rest, Between, Before, After string
	Precision                                   int
}

var asciiText = regexp.MustCompile(`^[a-zA-Z0-9 _./$!?:,+-]{1,120}$`)
var wordsIn = regexp.MustCompile(`[A-Za-z0-9]+`)
var unsigned = regexp.MustCompile(`^(0|[1-9][0-9]{0,14})$`)
var dateIn = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

func wordList(s string) []string {
	if !asciiText.MatchString(s) {
		return nil
	}
	var list []string
	for _, w := range wordsIn.FindAllString(s, -1) {
		start := 0
		upper := func(c byte) bool { return c >= 'A' && c <= 'Z' }
		lower := func(c byte) bool { return c >= 'a' && c <= 'z' }
		for i := 1; i < len(w); i++ {
			if upper(w[i]) && (lower(w[i-1]) || upper(w[i-1]) && i+1 < len(w) && lower(w[i+1])) {
				list = append(list, w[start:i])
				start = i
			}
		}
		list = append(list, w[start:])
	}
	return list
}
func paint(s, mode string) string {
	switch mode {
	case "small":
		return strings.ToLower(s)
	case "caps":
		return strings.ToUpper(s)
	case "initial":
		return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
	}
	return ""
}
func summary(s, mode string) string {
	var values []int64
	if len(s) > 120 || json.Unmarshal([]byte(s), &values) != nil || len(values) == 0 || len(values) > 20 || strings.Contains(s, "null") {
		return ""
	}
	total, lo, hi := int64(0), values[0], values[0]
	for _, v := range values {
		if v > 1000000000000 || v < -1000000000000 {
			return ""
		}
		total += v
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	switch mode {
	case "total":
		return strconv.FormatInt(total, 10)
	case "least":
		return strconv.FormatInt(lo, 10)
	case "most":
		return strconv.FormatInt(hi, 10)
	case "count":
		return strconv.Itoa(len(values))
	case "average":
		return strconv.FormatFloat(float64(total)/float64(len(values)), 'f', -1, 64)
	}
	return ""
}
func elapsed(n int64) string {
	var parts []string
	for i, units := range []int64{86400000, 3600000, 60000} {
		if n >= units {
			parts = append(parts, fmt.Sprint(n/units)+[]string{"d", "h", "m"}[i])
			n %= units
		}
	}
	if n >= 1000 || len(parts) > 0 && n >= 100 {
		seconds := strconv.FormatInt(n/1000, 10)
		if n%1000 >= 100 {
			seconds += "." + strconv.FormatInt(n%1000/100, 10)
		}
		parts = append(parts, seconds+"s")
	} else if len(parts) == 0 {
		parts = append(parts, fmt.Sprint(n)+"ms")
	}
	return strings.Join(parts, " ")
}
func (f layout) render(s string) string {
	if len(s) == 0 || len(s) > 120 {
		return ""
	}
	switch f.Family {
	case "label":
		parts := wordList(s)
		if len(parts) == 0 {
			return ""
		}
		for i, w := range parts {
			mode := f.Rest
			if i == 0 {
				mode = f.First
			}
			parts[i] = paint(w, mode)
			if parts[i] == "" {
				return ""
			}
		}
		return f.Before + strings.Join(parts, f.Between) + f.After
	case "list":
		return summary(s, f.First)
	case "date":
		if !dateIn.MatchString(s) {
			return ""
		}
		t, e := time.Parse("2006-01-02", s)
		if e != nil {
			return ""
		}
		formats := map[string]string{"year": "2006", "month": "01", "day": "02", "long": "02 January 2006", "short": "02 Jan 2006", "weekday": "Monday", "monthname": "January", "us": "01/02/2006", "uk": "02/01/2006", "eu": "02.01.2006", "ymd": "2006/01/02"}
		if l := formats[f.First]; l != "" {
			return t.Format(l)
		}
		return ""
	}
	if !unsigned.MatchString(s) {
		return ""
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return ""
	}
	switch f.Family {
	case "elapsed":
		return elapsed(n)
	case "capacity":
		size := float64(n)
		i := 0
		for size >= 1000 {
			i++
			size /= 1000
		}
		out := strconv.FormatFloat(size, 'g', 3, 64)
		if strings.ContainsAny(out, "eE") {
			out = "1000"
		}
		return out + " " + []string{"B", "kB", "MB", "GB", "TB"}[i]
	case "amount":
		if f.Precision < 0 || f.Precision > 4 {
			return ""
		}
		if f.Between != "" {
			for i := len(s) - 3; i > 0; i -= 3 {
				s = s[:i] + f.Between + s[i:]
			}
		}
		if f.Precision > 0 {
			s += f.Rest + strings.Repeat("0", f.Precision)
		}
		return f.Before + s + f.After
	}
	return ""
}

func registerLayout(name, data string) {
	var f layout
	if err := json.Unmarshal([]byte(data), &f); err != nil {
		panic("invalid invoice display rule")
	}
	register(name, "plain", f.render)
}
