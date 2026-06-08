// Package domain holds pure business logic with no external dependencies.
package domain

// DayStatus is the entitlement status of a single day for a child.
type DayStatus int

const (
	// StatusNeutral marks a day with no assigned tasks, or a future day.
	StatusNeutral DayStatus = iota
	// StatusRed marks a past/present day where none of the tasks were done.
	StatusRed
	// StatusYellow marks a day where some but not all tasks were done.
	StatusYellow
	// StatusGreen marks a fully completed day.
	StatusGreen
)

// String returns the lowercase name used in JSON payloads.
func (s DayStatus) String() string {
	switch s {
	case StatusRed:
		return "red"
	case StatusYellow:
		return "yellow"
	case StatusGreen:
		return "green"
	default:
		return "neutral"
	}
}

// ComputeDayStatus derives the day's status from the number of assigned tasks
// (total), how many were completed (done), and whether the day is in the
// future. See PRD §7.
func ComputeDayStatus(total, done int, isFuture bool) DayStatus {
	switch {
	case isFuture || total == 0:
		return StatusNeutral
	case done == 0:
		return StatusRed
	case done >= total:
		return StatusGreen
	default:
		return StatusYellow
	}
}
