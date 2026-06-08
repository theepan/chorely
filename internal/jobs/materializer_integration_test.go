//go:build integration

package jobs

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/theepan/chorely/internal/domain"
	"github.com/theepan/chorely/internal/store"
	"github.com/theepan/chorely/internal/store/db"
)

// itestSchema is a dedicated, isolated schema for the jobs integration tests so
// they never collide with application data or other test suites.
const itestSchema = "chorely_jobs_itest"

// setupMaterializer connects to TEST_DATABASE_URL, drops and recreates the test
// schema, runs migrations, and returns a Store plus a Materializer pinned to
// America/Toronto. The test is skipped when TEST_DATABASE_URL is unset.
//
// To keep the materialization assertions focused, it clears the seeded
// schedule_rules so each test controls exactly which rules exist.
func setupMaterializer(t *testing.T) (*store.Store, *Materializer, *time.Location, context.Context) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}

	ctx := context.Background()

	st, err := store.New(ctx, dsn, itestSchema)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}

	if _, err := st.Pool().Exec(ctx, "drop schema if exists "+itestSchema+" cascade"); err != nil {
		st.Close()
		t.Fatalf("drop schema: %v", err)
	}
	if _, err := st.Pool().Exec(ctx, "create schema "+itestSchema); err != nil {
		st.Close()
		t.Fatalf("create schema: %v", err)
	}
	if err := st.Migrate(ctx); err != nil {
		st.Close()
		t.Fatalf("Migrate: %v", err)
	}

	// Start from an empty schedule so each test asserts on its own rules.
	if _, err := st.Pool().Exec(ctx, "delete from schedule_rules"); err != nil {
		st.Close()
		t.Fatalf("clear schedule_rules: %v", err)
	}

	t.Cleanup(func() {
		_, _ = st.Pool().Exec(context.Background(), "drop schema if exists "+itestSchema+" cascade")
		st.Close()
	})

	loc, err := domain.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}

	return st, NewMaterializer(st, loc), loc, ctx
}

// childID fetches the seeded child "sam" and returns its ID.
func childID(t *testing.T, st *store.Store, ctx context.Context) int64 {
	t.Helper()
	sam, err := st.Queries().GetChildBySlug(ctx, "sam")
	if err != nil {
		t.Fatalf("GetChildBySlug(sam): %v", err)
	}
	return sam.ID
}

// taskBySlug resolves a seeded catalog task slug to its id.
func taskBySlug(t *testing.T, st *store.Store, ctx context.Context, slug string) int64 {
	t.Helper()
	var id int64
	if err := st.Pool().QueryRow(ctx, "select id from tasks where slug = $1", slug).Scan(&id); err != nil {
		t.Fatalf("task by slug %q: %v", slug, err)
	}
	return id
}

// addRule wires a catalog task to a child on a weekday.
func addRule(t *testing.T, st *store.Store, ctx context.Context, child, task int64, weekday int16) {
	t.Helper()
	if err := st.Queries().AddScheduleRule(ctx, db.AddScheduleRuleParams{
		ChildID: child,
		TaskID:  task,
		Weekday: weekday,
	}); err != nil {
		t.Fatalf("AddScheduleRule: %v", err)
	}
}

// dueWeekdays returns the weekday (Sun=0..Sat=6) of every assignment for the
// given child, sorted by due date. A Postgres date scanned into a time.Time
// arrives as midnight UTC, so the calendar weekday is read directly off that
// value (converting to another location would wrongly shift the calendar day).
func dueWeekdays(t *testing.T, st *store.Store, ctx context.Context, childID int64) []time.Weekday {
	t.Helper()
	rows, err := st.Pool().Query(ctx,
		"select due_date from task_assignments where child_id = $1 order by due_date", childID)
	if err != nil {
		t.Fatalf("query due dates: %v", err)
	}
	defer rows.Close()

	var out []time.Weekday
	for rows.Next() {
		var d time.Time
		if err := rows.Scan(&d); err != nil {
			t.Fatalf("scan due_date: %v", err)
		}
		out = append(out, d.Weekday())
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows.Err: %v", err)
	}
	return out
}

func countAssignments(t *testing.T, st *store.Store, ctx context.Context, childID int64) int {
	t.Helper()
	var n int
	if err := st.Pool().QueryRow(ctx,
		"select count(*) from task_assignments where child_id = $1", childID).Scan(&n); err != nil {
		t.Fatalf("count assignments: %v", err)
	}
	return n
}

func TestMaterializeFromScheduleRules(t *testing.T) {
	st, m, loc, ctx := setupMaterializer(t)
	sam := childID(t, st, ctx)

	// Wire piano to Sam on Mon/Wed/Fri = [1,3,5].
	piano := taskBySlug(t, st, ctx, "piano")
	for _, wd := range []int16{1, 3, 5} {
		addRule(t, st, ctx, sam, piano, wd)
	}

	const horizon = 14
	created, err := m.Materialize(ctx, horizon)
	if err != nil {
		t.Fatalf("Materialize: %v", err)
	}

	today := domain.Today(loc)
	want := domain.DatesForWeekdays([]int{1, 3, 5}, today, today.AddDate(0, 0, horizon), loc)
	if created != len(want) {
		t.Fatalf("created = %d, want %d", created, len(want))
	}

	got := dueWeekdays(t, st, ctx, sam)
	if len(got) != len(want) {
		t.Fatalf("rows in db = %d, want %d", len(got), len(want))
	}
	allowed := map[time.Weekday]bool{time.Monday: true, time.Wednesday: true, time.Friday: true}
	for i, wd := range got {
		if !allowed[wd] {
			t.Errorf("assignment %d has weekday %v, not in Mon/Wed/Fri", i, wd)
		}
	}
}

func TestMaterializeIdempotent(t *testing.T) {
	st, m, _, ctx := setupMaterializer(t)
	sam := childID(t, st, ctx)

	read := taskBySlug(t, st, ctx, "read")
	for _, wd := range []int16{1, 3, 5} {
		addRule(t, st, ctx, sam, read, wd)
	}

	first, err := m.Materialize(ctx, 14)
	if err != nil {
		t.Fatalf("Materialize first: %v", err)
	}
	if first == 0 {
		t.Fatalf("first run created 0 assignments, expected some")
	}
	afterFirst := countAssignments(t, st, ctx, sam)

	second, err := m.Materialize(ctx, 14)
	if err != nil {
		t.Fatalf("Materialize second: %v", err)
	}
	if second != 0 {
		t.Errorf("second run created = %d, want 0 (idempotent)", second)
	}
	if afterSecond := countAssignments(t, st, ctx, sam); afterSecond != afterFirst {
		t.Errorf("row count changed after second run: %d -> %d", afterFirst, afterSecond)
	}
}

func TestMaterializeSkipsInactiveTask(t *testing.T) {
	st, m, _, ctx := setupMaterializer(t)
	sam := childID(t, st, ctx)

	// Wire a task on every weekday, then deactivate it. Its rules must be
	// excluded because ListActiveScheduleForChild joins on active tasks.
	plants := taskBySlug(t, st, ctx, "plants")
	for wd := int16(0); wd <= 6; wd++ {
		addRule(t, st, ctx, sam, plants, wd)
	}
	if _, err := st.Pool().Exec(ctx, "update tasks set active = false where id = $1", plants); err != nil {
		t.Fatalf("deactivate task: %v", err)
	}

	created, err := m.Materialize(ctx, 14)
	if err != nil {
		t.Fatalf("Materialize: %v", err)
	}
	if created != 0 {
		t.Errorf("created = %d, want 0 for inactive task", created)
	}
	if n := countAssignments(t, st, ctx, sam); n != 0 {
		t.Errorf("assignments in db = %d, want 0", n)
	}
}

func TestMaterializeNoRules(t *testing.T) {
	st, m, _, ctx := setupMaterializer(t)
	sam := childID(t, st, ctx)

	// No schedule rules at all (cleared in setup): nothing to materialize.
	created, err := m.Materialize(ctx, 14)
	if err != nil {
		t.Fatalf("Materialize: %v", err)
	}
	if created != 0 {
		t.Errorf("created = %d, want 0 with no rules", created)
	}
	if n := countAssignments(t, st, ctx, sam); n != 0 {
		t.Errorf("assignments in db = %d, want 0", n)
	}
}
