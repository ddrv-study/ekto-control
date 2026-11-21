package humanize

import (
	"fmt"
	"strings"
	"time"
)

func Duration(duration time.Duration) string {
	type item struct {
		letter   string
		diration time.Duration
	}

	if duration == 0 {
		return "0ms"
	}

	units := []item{
		{"d", 24 * time.Hour},
		{"h", time.Hour},
		{"m", time.Minute},
		{"s", time.Second},
		{"ms", time.Microsecond},
		{"µs", time.Millisecond},
	}

	var parts []string
	for _, u := range units {
		if duration >= u.diration {
			val := duration / u.diration
			duration %= u.diration
			parts = append(parts, fmt.Sprintf("%d%s", val, u.letter))
		}
	}

	return strings.Join(parts, " ")
}
