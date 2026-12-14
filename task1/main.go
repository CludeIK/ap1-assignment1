package main

import (
	"errors"
	"fmt"
	"math"
)

const (
	_        = iota
	KB int64 = 1 << (10 * iota)
	MB
	GB
	TB
)

const (
	SecondsPerMinute = 60
	SecondsPerHour   = 3600
)

func HumanSize(bytes int64) string {
	if bytes < 0 {
		return "invalid"
	}
	if bytes < KB {
		return fmt.Sprintf("%d B", bytes)
	}

	units := []struct {
		name string
		size int64
	}{
		{"TB", TB},
		{"GB", GB},
		{"MB", MB},
		{"KB", KB},
	}

	for _, u := range units {
		if bytes >= u.size {
			val := float64(bytes) / float64(u.size)
			return fmt.Sprintf("%.2f %s", val, u.name)
		}
	}
	return fmt.Sprintf("%d B", bytes)
}

func FormatDuration(seconds int) string {
	if seconds < 0 {
		return "invalid"
	}
	h := seconds / SecondsPerHour
	rem := seconds % SecondsPerHour
	m := rem / SecondsPerMinute
	s := rem % SecondsPerMinute

	if h > 0 {
		return fmt.Sprintf("%dh %02dm %02ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

func ReadingTime(pages int, pagesPerHour float64) (string, error) {
	if pages < 0 {
		return "", errors.New("pages must be non-negative")
	}
	if pagesPerHour <= 0 {
		return "", errors.New("pages per hour must be positive")
	}

	totalSeconds := int(math.Round((float64(pages) / pagesPerHour) * float64(SecondsPerHour)))
	return FormatDuration(totalSeconds), nil
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n",
		HumanSize(0),
		HumanSize(512),
		HumanSize(1536),
		HumanSize(5*MB),
	)
		fmt.Printf("%s | %s | %s\n",
			HumanSize(3*GB),
			HumanSize(TB),
			HumanSize(-10),
		)
	fmt.Printf("%s | %s | %s | %s\n",
		FormatDuration(2*SecondsPerHour+5*SecondsPerMinute+9),
		FormatDuration(5*SecondsPerMinute+9),
		FormatDuration(9),
		FormatDuration(-5),
	)

	if res, err := ReadingTime(352, 40); err == nil {
		fmt.Printf("352 pages at 40 pages/hour: %s\n", res)
	}
	if res, err := ReadingTime(120, 45); err == nil {
		fmt.Printf("120 pages at 45 pages/hour: %s\n", res)
	}
	if _, err := ReadingTime(100, 0); err != nil {
		fmt.Printf("error: %v\n", err)
	}
}