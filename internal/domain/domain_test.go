package domain

import (
	"testing"
	"time"
)

func TestDayStatusString(t *testing.T) {
	tests := []struct {
		status DayStatus
		want   string
	}{
		{StatusNeutral, "neutral"},
		{StatusRed, "red"},
		{StatusYellow, "yellow"},
		{StatusGreen, "green"},
		{DayStatus(99), "neutral"},
	}
	for _, tt := range tests {
		if got := tt.status.String(); got != tt.want {
			t.Errorf("DayStatus(%d).String() = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestComputeDayStatus(t *testing.T) {
	tests := []struct {
		name     string
		total    int
		done     int
		isFuture bool
		want     DayStatus
	}{
		{"future with tasks → neutral", 3, 1, true, StatusNeutral},
		{"future no tasks → neutral", 0, 0, true, StatusNeutral},
		{"no tasks → neutral", 0, 0, false, StatusNeutral},
		{"none done → red", 4, 0, false, StatusRed},
		{"partial → yellow", 4, 2, false, StatusYellow},
		{"one of many → yellow", 5, 1, false, StatusYellow},
		{"all done → green", 4, 4, false, StatusGreen},
		{"single done → green", 1, 1, false, StatusGreen},
		{"over done → green", 3, 5, false, StatusGreen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ComputeDayStatus(tt.total, tt.done, tt.isFuture); got != tt.want {
				t.Errorf("ComputeDayStatus(%d, %d, %v) = %v, want %v",
					tt.total, tt.done, tt.isFuture, got, tt.want)
			}
		})
	}
}

func TestLoadLocation(t *testing.T) {
	loc, err := LoadLocation("America/Toronto")
	if err != nil {
		t.Fatalf("LoadLocation(America/Toronto) error: %v", err)
	}
	if loc == nil {
		t.Fatal("LoadLocation returned nil location")
	}
	if loc.String() != "America/Toronto" {
		t.Errorf("loc = %q, want America/Toronto", loc.String())
	}

	if _, err := LoadLocation("Not/AZone"); err == nil {
		t.Error("expected error for invalid zone, got nil")
	}
}

func TestToday(t *testing.T) {
	loc, err := LoadLocation("America/Toronto")
	if err != nil {
		t.Fatalf("LoadLocation error: %v", err)
	}

	today := Today(loc)

	// Clock time must be zeroed.
	if today.Hour() != 0 || today.Minute() != 0 || today.Second() != 0 || today.Nanosecond() != 0 {
		t.Errorf("Today() has non-zero clock time: %v", today)
	}
	// Location must be the one we passed.
	if today.Location() != loc {
		t.Errorf("Today() location = %v, want %v", today.Location(), loc)
	}
	// Date must match the current date computed independently in loc.
	wantY, wantM, wantD := time.Now().In(loc).Date()
	gotY, gotM, gotD := today.Date()
	if gotY != wantY || gotM != wantM || gotD != wantD {
		t.Errorf("Today() date = %04d-%02d-%02d, want %04d-%02d-%02d",
			gotY, gotM, gotD, wantY, wantM, wantD)
	}
}

func TestDatesForWeekdays(t *testing.T) {
	loc := time.UTC
	d := func(y int, m time.Month, day int) time.Time {
		return time.Date(y, m, day, 0, 0, 0, 0, loc)
	}

	// 2026-06-01 is a Monday; 2026-06-07 is a Sunday.
	monday := d(2026, 6, 1)
	sunday := d(2026, 6, 7)

	tests := []struct {
		name     string
		weekdays []int
		from, to time.Time
		want     []time.Time
	}{
		{
			name:     "Mon/Wed/Fri over full week",
			weekdays: []int{1, 3, 5},
			from:     monday, to: sunday,
			want: []time.Time{d(2026, 6, 1), d(2026, 6, 3), d(2026, 6, 5)},
		},
		{
			name:     "all seven days",
			weekdays: []int{0, 1, 2, 3, 4, 5, 6},
			from:     monday, to: sunday,
			want: []time.Time{
				d(2026, 6, 1), d(2026, 6, 2), d(2026, 6, 3), d(2026, 6, 4),
				d(2026, 6, 5), d(2026, 6, 6), d(2026, 6, 7),
			},
		},
		{
			name:     "Sundays only",
			weekdays: []int{0},
			from:     monday, to: sunday,
			want: []time.Time{d(2026, 6, 7)},
		},
		{
			name:     "empty weekdays",
			weekdays: []int{},
			from:     monday, to: sunday,
			want: nil,
		},
		{
			name:     "single-day range matching",
			weekdays: []int{1},
			from:     monday, to: monday,
			want: []time.Time{d(2026, 6, 1)},
		},
		{
			name:     "single-day range not matching",
			weekdays: []int{0},
			from:     monday, to: monday,
			want: nil,
		},
		{
			name:     "reversed range → empty",
			weekdays: []int{1, 2, 3, 4, 5, 6, 0},
			from:     sunday, to: monday,
			want: nil,
		},
		{
			name:     "normalizes non-midnight inputs",
			weekdays: []int{3},
			from:     time.Date(2026, 6, 1, 23, 59, 0, 0, loc),
			to:       time.Date(2026, 6, 7, 1, 0, 0, 0, loc),
			want:     []time.Time{d(2026, 6, 3)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DatesForWeekdays(tt.weekdays, tt.from, tt.to, loc)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d dates %v, want %d %v", len(got), got, len(tt.want), tt.want)
			}
			for i := range got {
				if !got[i].Equal(tt.want[i]) {
					t.Errorf("dates[%d] = %v, want %v", i, got[i], tt.want[i])
				}
				if got[i].Location() != loc {
					t.Errorf("dates[%d] location = %v, want %v", i, got[i].Location(), loc)
				}
			}
		})
	}
}
