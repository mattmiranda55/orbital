package humanize

import (
	"testing"
	"time"
)

func TestBetweenMatchesCarbonTwoParts(t *testing.T) {
	start := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

	cases := []struct {
		end  time.Time
		want string
	}{
		{start.Add(2*time.Hour + 5*time.Minute + 30*time.Second), "2 hours 5 minutes"},
		{start, "1 second"},
		{start.Add(time.Minute), "1 minute"},
		{start.Add(27*time.Hour + 10*time.Minute), "1 day 3 hours"},
		{start.AddDate(0, 0, 15), "2 weeks 1 day"},
		{start.AddDate(0, 1, 3), "1 month 3 days"},
		{start.AddDate(1, 2, 0), "1 year 2 months"},
	}

	for _, c := range cases {
		if got := Between(start, c.end); got != c.want {
			t.Errorf("Between(%v) = %q, want %q", c.end.Sub(start), got, c.want)
		}
		if got := Between(c.end, start); got != c.want {
			t.Errorf("Between reversed (%v) = %q, want %q", c.end.Sub(start), got, c.want)
		}
	}
}

func TestISODurationCascadesLikeCarbon(t *testing.T) {
	cases := map[string]string{
		"P1DT2H":     "1 day 2 hours",
		"PT0S":       "0 seconds",
		"P35D":       "1 month 1 week",
		"PT90M":      "1 hour 30 minutes",
		"P2DT3H4M5S": "2 days 3 hours",
		"PT45.5S":    "45 seconds",
	}

	for value, want := range cases {
		got, err := ISODuration(value)
		if err != nil {
			t.Fatalf("ISODuration(%q): %v", value, err)
		}
		if got != want {
			t.Errorf("ISODuration(%q) = %q, want %q", value, got, want)
		}
	}
}

func TestISODurationRejectsOtherText(t *testing.T) {
	for _, value := range []string{"", "P", "PT", "2 days", "P1H"} {
		if _, err := ISODuration(value); err == nil {
			t.Errorf("ISODuration(%q) succeeded, want an error", value)
		}
	}
}
