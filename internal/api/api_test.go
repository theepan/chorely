package api

import (
	"testing"
	"time"
)

func TestParseMonth(t *testing.T) {
	loc := time.UTC

	t.Run("explicit", func(t *testing.T) {
		got, err := parseMonth("2026-06", loc)
		if err != nil {
			t.Fatalf("parseMonth: %v", err)
		}
		want := time.Date(2026, time.June, 1, 0, 0, 0, 0, loc)
		if !got.Equal(want) {
			t.Errorf("parseMonth(2026-06) = %v, want %v", got, want)
		}
	})

	t.Run("empty is current month", func(t *testing.T) {
		got, err := parseMonth("", loc)
		if err != nil {
			t.Fatalf("parseMonth: %v", err)
		}
		now := time.Now().In(loc)
		if got.Year() != now.Year() || got.Month() != now.Month() || got.Day() != 1 {
			t.Errorf("parseMonth(\"\") = %v, want first of current month", got)
		}
	})

	t.Run("bad values", func(t *testing.T) {
		for _, s := range []string{"2026-13", "2026", "June", "2026/06", "2026-6-1"} {
			if _, err := parseMonth(s, loc); err == nil {
				t.Errorf("parseMonth(%q) = nil error, want error", s)
			}
		}
	})
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Vacuum living room":   "vacuum-living-room",
		"  Trim  Spaces  ":     "trim-spaces",
		"Take out the trash!":  "take-out-the-trash",
		"Café & Crème":         "caf-cr-me",
		"Already-slug":         "already-slug",
		"123 Numbers":          "123-numbers",
		"---weird---":          "weird",
	}
	for in, want := range cases {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}
