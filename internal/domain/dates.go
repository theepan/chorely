package domain

import (
	"time"

	// Embed the timezone database so LoadLocation works regardless of the
	// host OS having tz data installed (e.g. minimal LXC containers).
	_ "time/tzdata"
)

// LoadLocation loads a named time.Location, relying on the embedded tzdata so it
// works regardless of the host OS having tz data installed. Callers handle the
// error (a bad zone name) themselves.
func LoadLocation(name string) (*time.Location, error) {
	return time.LoadLocation(name)
}

// Today returns the current date in loc with the clock time zeroed.
func Today(loc *time.Location) time.Time {
	return dateOnly(time.Now().In(loc), loc)
}

// dateOnly returns t's calendar date in loc with the clock time zeroed.
func dateOnly(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// DatesForWeekdays returns every local date in the inclusive range [from, to]
// whose weekday is present in weekdays (Go's time.Weekday numbering, Sunday=0
// .. Saturday=6). from and to are normalized to midnight in loc. An empty
// weekday set, or a range where to is before from, yields no dates.
func DatesForWeekdays(weekdays []int, from, to time.Time, loc *time.Location) []time.Time {
	if len(weekdays) == 0 {
		return nil
	}

	want := make(map[time.Weekday]bool, len(weekdays))
	for _, wd := range weekdays {
		want[time.Weekday(wd)] = true
	}

	start := dateOnly(from, loc)
	end := dateOnly(to, loc)
	if end.Before(start) {
		return nil
	}

	var out []time.Time
	for cur := start; !cur.After(end); cur = cur.AddDate(0, 0, 1) {
		if want[cur.Weekday()] {
			out = append(out, cur)
		}
	}
	return out
}
