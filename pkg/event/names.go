package event

import (
	"regexp"
	"sort"
	"strings"
)

// DisplayName returns the name names maps code to, or code itself when names has none.
func DisplayName(code string, names map[string]string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return ""
	}
	if name := strings.TrimSpace(names[code]); name != "" {
		return name
	}
	return code
}

// DisplayNames maps each code to its display name, in order with repeats removed.
func DisplayNames(codes []string, names map[string]string) []string {
	if len(codes) == 0 {
		return nil
	}
	out := make([]string, 0, len(codes))
	seen := map[string]struct{}{}
	for _, code := range codes {
		name := DisplayName(code, names)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	return out
}

// ExpandNames writes display names in place of codes in text. It first drops a code in brackets after a
// name, so "Ana Ruiz (ANA)" becomes "Ana Ruiz", then swaps each remaining code for its name, longest code
// first. With no names it returns text unchanged.
func (c *Codes) ExpandNames(text string, names map[string]string) string {
	if text == "" || len(names) == 0 {
		return text
	}
	codes := make([]string, 0, len(names))
	for code := range names {
		codes = append(codes, code)
	}
	sort.Slice(codes, func(i, j int) bool {
		if len(codes[i]) != len(codes[j]) {
			return len(codes[i]) > len(codes[j])
		}
		return codes[i] < codes[j]
	})

	out := c.suffix.ReplaceAllString(text, "")
	for _, code := range codes {
		name := names[code]
		out = strings.ReplaceAll(out, code+"'s", name+"'s")
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(code) + `\b`)
		out = re.ReplaceAllString(out, name)
	}
	return out
}
