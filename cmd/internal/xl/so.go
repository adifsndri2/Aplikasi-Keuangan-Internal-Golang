package xl

import "regexp"

var soRe = regexp.MustCompile(`(?i)^[[:space:]]*S[O0][[:space:]]*([0-9]+)`)

func NormalizeSO(s string) string {
	m := soRe.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	return "SO" + m[1]
}