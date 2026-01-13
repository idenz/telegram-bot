package formater

import (
	"fmt"
	"strings"
)

func FormatRupiah(value int64) string {
	s := fmt.Sprintf("%d", value) // "1250000"
	n := len(s)
	if n <= 3 {
		return "Rp " + s
	}

	var result []string
	for i := n; i > 0; i -= 3 {
		start := i - 3
		if start < 0 {
			start = 0
		}
		result = append([]string{s[start:i]}, result...)
	}

	return "Rp " + strings.Join(result, ".")
}
