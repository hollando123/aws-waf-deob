package main

import (
	"math"
	"strconv"
	"strings"
	"unicode"
)

func parseIntJS(s string) float64 {
	var result strings.Builder
	for _, let := range s {
		if unicode.IsDigit(let) {
			result.WriteRune(let)
			continue
		}
		break
	}

	f, err := strconv.ParseFloat(result.String(), 64)
	if err != nil {
		return math.NaN()
	}

	return f
}
