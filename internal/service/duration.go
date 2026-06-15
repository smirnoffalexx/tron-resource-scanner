package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const maxScanDuration = 24 * time.Hour

func ParseDuration(raw string) (time.Duration, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return 0, fmt.Errorf("duration is required")
	}

	// time.ParseDuration does not support days.
	if strings.HasSuffix(raw, "d") {
		num := strings.TrimSuffix(raw, "d")
		if num == "" {
			return 0, fmt.Errorf("invalid duration %q: use formats like 1m, 30m, 1h, 1d", raw)
		}
		days, err := strconv.Atoi(num)
		if err != nil || days <= 0 {
			return 0, fmt.Errorf("invalid duration %q: use formats like 1m, 30m, 1h, 1d", raw)
		}
		d := time.Duration(days) * 24 * time.Hour
		if d > maxScanDuration {
			return 0, fmt.Errorf("duration cannot exceed 1d")
		}
		return d, nil
	}

	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q: use formats like 1m, 30m, 1h, 1d", raw)
	}
	if d <= 0 {
		return 0, fmt.Errorf("duration must be positive")
	}
	if d > maxScanDuration {
		return 0, fmt.Errorf("duration cannot exceed 1d")
	}
	return d, nil
}
