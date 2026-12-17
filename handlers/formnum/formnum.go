// Package formnum reads optional numeric form fields without turning bad input into stored defaults.
package formnum

import (
	"math"
	"strconv"
	"strings"
)

// Amount reads an optional non-negative amount such as a price or tariff. An empty field gives 0.
// It reports false for text that is not a number, NaN, infinity or a negative value.
func Amount(raw string) (float64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, true
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0, false
	}
	return v, true
}

// Count reads an optional non-negative whole number. An empty field gives def.
// It reports false for text that is not a whole number or is negative.
func Count(raw string, def int) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def, true
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return 0, false
	}
	return v, true
}
