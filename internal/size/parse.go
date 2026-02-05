package size

import (
	"fmt"
	"strconv"
	"strings"
)

type unitMultiplier struct {
	unit string
	mul  int64
}

var multipliers = []unitMultiplier{
	{unit: "GIB", mul: 1024 * 1024 * 1024},
	{unit: "MIB", mul: 1024 * 1024},
	{unit: "KIB", mul: 1024},
	{unit: "GB", mul: 1000 * 1000 * 1000},
	{unit: "MB", mul: 1000 * 1000},
	{unit: "KB", mul: 1000},
	{unit: "B", mul: 1},
}

func ParseBytes(raw string) (int64, error) {
	value := strings.ToUpper(strings.TrimSpace(raw))
	if value == "" {
		return 0, fmt.Errorf("empty size")
	}

	for _, entry := range multipliers {
		if strings.HasSuffix(value, entry.unit) {
			numeric := strings.TrimSpace(strings.TrimSuffix(value, entry.unit))
			num, err := strconv.ParseFloat(numeric, 64)
			if err != nil {
				return 0, fmt.Errorf("invalid numeric value")
			}
			size := int64(num * float64(entry.mul))
			if size <= 0 {
				return 0, fmt.Errorf("size must be > 0")
			}
			return size, nil
		}
	}

	num, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("unsupported size %q", raw)
	}
	if num <= 0 {
		return 0, fmt.Errorf("size must be > 0")
	}
	return num, nil
}
