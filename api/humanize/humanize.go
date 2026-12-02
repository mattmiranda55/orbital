// Package humanize writes lengths of time the way the PHP app's Carbon calls did,
// so notification text and launch details read the same after the port.
package humanize

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var units = []string{"year", "month", "week", "day", "hour", "minute", "second"}

// Between matches Carbon's diffForHumans with DIFF_ABSOLUTE and two parts: "2 hours 5 minutes".
func Between(a, b time.Time) string {
	a, b = a.UTC(), b.UTC()
	if b.Before(a) {
		a, b = b, a
	}

	years := 0
	for !a.AddDate(years+1, 0, 0).After(b) {
		years++
	}
	months := 0
	for !a.AddDate(years, months+1, 0).After(b) {
		months++
	}
	rest := b.Sub(a.AddDate(years, months, 0))
	days := int(rest / (24 * time.Hour))
	rest -= time.Duration(days) * 24 * time.Hour

	counts := []int{years, months, days / 7, days % 7, int(rest / time.Hour), int(rest % time.Hour / time.Minute), int(rest % time.Minute / time.Second)}
	text := parts(counts, 2)
	if text == "" {
		return "1 second"
	}

	return text
}

var isoDuration = regexp.MustCompile(`^P(?:(\d+)Y)?(?:(\d+)M)?(?:(\d+)W)?(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+(?:\.\d+)?)S)?)?$`)

// ISODuration matches CarbonInterval::make($iso)->cascade()->forHumans(['parts' => 2]), where a month cascades from four weeks.
func ISODuration(value string) (string, error) {
	match := isoDuration.FindStringSubmatch(value)
	if match == nil || value == "P" || strings.HasSuffix(value, "T") {
		return "", fmt.Errorf("humanize: %q is not an ISO 8601 duration", value)
	}

	number := func(i int) int64 {
		if match[i] == "" {
			return 0
		}
		n, _ := strconv.ParseFloat(match[i], 64)

		return int64(n)
	}
	const (
		minute = 60
		hour   = 60 * minute
		day    = 24 * hour
		week   = 7 * day
		month  = 4 * week
		year   = 12 * month
	)
	total := number(1)*year + number(2)*month + number(3)*week + number(4)*day + number(5)*hour + number(6)*minute + number(7)

	sizes := []int64{year, month, week, day, hour, minute, 1}
	counts := make([]int, len(sizes))
	for i, size := range sizes {
		counts[i] = int(total / size)
		total %= size
	}

	text := parts(counts, 2)
	if text == "" {
		return "0 seconds", nil
	}

	return text, nil
}

func parts(counts []int, limit int) string {
	var words []string
	for i, count := range counts {
		if count == 0 {
			continue
		}
		word := units[i]
		if count != 1 {
			word += "s"
		}
		words = append(words, fmt.Sprintf("%d %s", count, word))
		if len(words) == limit {
			break
		}
	}

	return strings.Join(words, " ")
}
