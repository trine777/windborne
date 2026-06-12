package domain

import "strings"

// NormalizeAmount trims the surplus trailing zeros a numeric(38,8) text
// cast carries (e.g. "600.00000000" -> "600.00") while keeping at least
// two decimals; money stays a decimal string end to end (api_spec §0).
func NormalizeAmount(raw string) string {
	raw = strings.TrimSpace(raw)
	intPart, frac, ok := strings.Cut(raw, ".")
	if !ok {
		return raw + ".00"
	}
	frac = strings.TrimRight(frac, "0")
	for len(frac) < 2 {
		frac += "0"
	}
	return intPart + "." + frac
}
