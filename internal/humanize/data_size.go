package humanize

import (
	"fmt"
	"strings"
)

func Bytes(size uint64) string {
	type item struct {
		letter string
		size   uint64
	}

	if size == 0 {
		return "0B"
	}

	units := []item{
		{"E", 1 << 60}, // Эксабайты (1024^6)
		{"P", 1 << 50}, // Петабайты (1024^5)
		{"T", 1 << 40}, // Терабайты (1024^4)
		{"G", 1 << 30}, // Гигабайты (1024^3)
		{"M", 1 << 20}, // Мегабайты (1024^2)
		{"K", 1 << 10}, // Килобайты (1024^1)
		{"B", 1},       // Байты
	}

	var parts []string
	for _, u := range units {
		if size >= u.size {
			val := size / u.size
			size %= u.size
			parts = append(parts, fmt.Sprintf("%d%s", val, u.letter))
		}
	}

	return strings.Join(parts, " ")
}
