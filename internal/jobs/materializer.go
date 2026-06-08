// Package jobs contains background jobs for the Chorely app, such as the
// recurrence materialization job that turns recurring task definitions into
// concrete dated assignments.
package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/theepan/chorely/internal/domain"
	"github.com/theepan/chorely/internal/store"
	"github.com/theepan/chorely/internal/store/db"
)

// Materializer turns each child's active schedule rules into concrete, dated
// task assignments. It is idempotent: assignments already present are left
// untouched because the underlying insert uses ON CONFLICT DO NOTHING.
type Materializer struct {
	store *store.Store
	loc   *time.Location
}

// NewMaterializer returns a Materializer that resolves dates in loc.
func NewMaterializer(s *store.Store, loc *time.Location) *Materializer {
	return &Materializer{store: s, loc: loc}
}

// Materialize ensures every (child, task, weekday) schedule rule on an active
// catalog task has an assignment for each of its matching local dates within
// the inclusive window [Today, Today+horizonDays].
//
// It iterates the children, then the active schedule rules per child, creating
// an assignment on each matching local date. It returns the number of
// assignments actually inserted (rows that already existed are skipped via ON
// CONFLICT DO NOTHING), so repeated runs over the same window report created == 0.
func (m *Materializer) Materialize(ctx context.Context, horizonDays int) (created int, err error) {
	q := m.store.Queries()

	children, err := q.ListChildren(ctx)
	if err != nil {
		return 0, fmt.Errorf("jobs: list children: %w", err)
	}

	today := domain.Today(m.loc)
	horizon := today.AddDate(0, 0, horizonDays)

	for _, child := range children {
		rules, err := q.ListActiveScheduleForChild(ctx, child.ID)
		if err != nil {
			return created, fmt.Errorf("jobs: list schedule for child %d: %w", child.ID, err)
		}

		for _, rule := range rules {
			for _, date := range domain.DatesForWeekdays([]int{int(rule.Weekday)}, today, horizon, m.loc) {
				n, err := q.CreateAssignmentReturning(ctx, db.CreateAssignmentReturningParams{
					TaskID:  rule.TaskID,
					ChildID: child.ID,
					DueDate: dateToPgDate(date),
				})
				if err != nil {
					return created, fmt.Errorf("jobs: create assignment (child %d, task %d, due %s): %w",
						child.ID, rule.TaskID, date.Format("2006-01-02"), err)
				}
				created += int(n)
			}
		}
	}

	return created, nil
}

// dateToPgDate converts a calendar date to a pgtype.Date. Only the date portion
// is meaningful; the time-of-day and location are ignored by the date type.
func dateToPgDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}
