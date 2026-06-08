//go:build integration

package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/theepan/chorely/internal/store/db"
)

// itestSchema is a dedicated, isolated schema for the integration tests so they
// never collide with application data.
const itestSchema = "chorely_itest"

// setupStore connects to TEST_DATABASE_URL, drops and recreates the test
// schema, runs migrations, and returns a ready Store. The test is skipped when
// TEST_DATABASE_URL is unset.
func setupStore(t *testing.T) (*Store, context.Context) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}

	ctx := context.Background()

	st, err := New(ctx, dsn, itestSchema)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// Start from a clean slate so each run is reproducible.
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

	t.Cleanup(func() {
		_, _ = st.Pool().Exec(context.Background(), "drop schema if exists "+itestSchema+" cascade")
		st.Close()
	})

	return st, ctx
}

func dateOf(t *testing.T, y int, m time.Month, d int) pgtype.Date {
	t.Helper()
	var dt pgtype.Date
	if err := dt.Scan(time.Date(y, m, d, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("scan date: %v", err)
	}
	return dt
}

func TestMigrateIdempotent(t *testing.T) {
	st, ctx := setupStore(t)

	// setupStore already migrated once; running again must be a no-op.
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
}

func TestSeed(t *testing.T) {
	st, ctx := setupStore(t)
	q := st.Queries()

	sam, err := q.GetChildBySlug(ctx, "sam")
	if err != nil {
		t.Fatalf("GetChildBySlug(sam): %v", err)
	}
	if sam.Name != "Sam" || sam.Initial != "N" || sam.Age != 9 || sam.Theme != "coral" {
		t.Errorf("sam = %+v, want Sam/N/9/coral", sam)
	}

	alex, err := q.GetChildBySlug(ctx, "alex")
	if err != nil {
		t.Fatalf("GetChildBySlug(alex): %v", err)
	}
	if alex.Name != "Alex" || alex.Initial != "A" || alex.Age != 7 || alex.Theme != "teal" {
		t.Errorf("alex = %+v, want Alex/A/7/teal", alex)
	}

	children, err := q.ListChildren(ctx)
	if err != nil {
		t.Fatalf("ListChildren: %v", err)
	}
	if len(children) != 2 {
		t.Fatalf("ListChildren returned %d, want 2", len(children))
	}

	// 12 catalog chores, spot-checking points/emoji from data.js.
	tasks, err := q.ListTasks(ctx)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(tasks) != 12 {
		t.Fatalf("ListTasks returned %d, want 12", len(tasks))
	}
	bySlug := map[string]db.Task{}
	for _, tk := range tasks {
		bySlug[tk.Slug] = tk
	}
	if hw := bySlug["hw"]; hw.Points != 15 || hw.Emoji != "📚" || hw.Title != "Homework" {
		t.Errorf("hw = %+v, want points 15 emoji 📚", hw)
	}
	if bed := bySlug["bed"]; bed.Points != 5 || bed.Sort != 0 {
		t.Errorf("bed = %+v, want points 5 sort 0", bed)
	}

	// 8 rewards (active), spot-checking cost/tag.
	rewards, err := q.ListRewards(ctx)
	if err != nil {
		t.Fatalf("ListRewards: %v", err)
	}
	if len(rewards) != 8 {
		t.Fatalf("ListRewards returned %d, want 8", len(rewards))
	}
	var sleepover db.Reward
	for _, r := range rewards {
		if r.Slug == "sleepover" {
			sleepover = r
		}
	}
	if sleepover.Cost != 200 || sleepover.Tag != "social" {
		t.Errorf("sleepover = %+v, want cost 200 tag social", sleepover)
	}

	// schedule_rules: sum of all data.js schedule entries = 32 (sam) + 29 (alex) = 61.
	rules, err := q.ListScheduleRules(ctx)
	if err != nil {
		t.Fatalf("ListScheduleRules: %v", err)
	}
	if len(rules) != 61 {
		t.Fatalf("ListScheduleRules returned %d, want 61", len(rules))
	}
}

func TestChildBalance(t *testing.T) {
	st, ctx := setupStore(t)
	q := st.Queries()

	sam, err := q.GetChildBySlug(ctx, "sam")
	if err != nil {
		t.Fatalf("GetChildBySlug: %v", err)
	}

	// Opening points are 0 in the seed; balance starts at 0.
	if bal, err := q.GetChildBalance(ctx, sam.ID); err != nil {
		t.Fatalf("GetChildBalance: %v", err)
	} else if bal != 0 {
		t.Fatalf("initial balance = %d, want 0", bal)
	}

	// Create two assignments (bed=5, hw=15) and complete them.
	bed := taskBySlug(t, st, ctx, "bed")
	hw := taskBySlug(t, st, ctx, "hw")
	due := dateOf(t, 2026, time.June, 3)

	for _, tid := range []int64{bed, hw} {
		if err := q.CreateAssignment(ctx, db.CreateAssignmentParams{
			TaskID:  tid,
			ChildID: sam.ID,
			DueDate: due,
		}); err != nil {
			t.Fatalf("CreateAssignment: %v", err)
		}
	}

	today, err := q.GetTodayAssignments(ctx, db.GetTodayAssignmentsParams{ChildID: sam.ID, DueDate: due})
	if err != nil {
		t.Fatalf("GetTodayAssignments: %v", err)
	}
	if len(today) != 2 {
		t.Fatalf("today assignments = %d, want 2", len(today))
	}
	for _, a := range today {
		if err := q.MarkAssignmentComplete(ctx, a.ID); err != nil {
			t.Fatalf("MarkAssignmentComplete: %v", err)
		}
	}

	// balance = opening(0) + earned(5+15) = 20.
	if bal, err := q.GetChildBalance(ctx, sam.ID); err != nil {
		t.Fatalf("GetChildBalance after complete: %v", err)
	} else if bal != 20 {
		t.Fatalf("balance after complete = %d, want 20", bal)
	}

	// Redeem a reward costing 12 -> balance drops to 8.
	reward := rewardBySlug(t, st, ctx, "tv30")
	if err := q.CreateRedemption(ctx, db.CreateRedemptionParams{
		ChildID:  sam.ID,
		RewardID: reward,
		Cost:     12,
	}); err != nil {
		t.Fatalf("CreateRedemption: %v", err)
	}
	if bal, err := q.GetChildBalance(ctx, sam.ID); err != nil {
		t.Fatalf("GetChildBalance after redemption: %v", err)
	} else if bal != 8 {
		t.Fatalf("balance after redemption = %d, want 8", bal)
	}
}

func TestAssignmentLifecycle(t *testing.T) {
	st, ctx := setupStore(t)
	q := st.Queries()

	sam, err := q.GetChildBySlug(ctx, "sam")
	if err != nil {
		t.Fatalf("GetChildBySlug: %v", err)
	}
	teeth := taskBySlug(t, st, ctx, "teeth")

	due := dateOf(t, 2026, time.June, 3)
	if err := q.CreateAssignment(ctx, db.CreateAssignmentParams{TaskID: teeth, ChildID: sam.ID, DueDate: due}); err != nil {
		t.Fatalf("CreateAssignment: %v", err)
	}

	today, err := q.GetTodayAssignments(ctx, db.GetTodayAssignmentsParams{ChildID: sam.ID, DueDate: due})
	if err != nil {
		t.Fatalf("GetTodayAssignments: %v", err)
	}
	if len(today) != 1 {
		t.Fatalf("GetTodayAssignments returned %d, want 1", len(today))
	}
	if today[0].Title != "Brush teeth" || today[0].Emoji != "🪥" || today[0].Points != 5 {
		t.Errorf("today row = %+v, want Brush teeth/🪥/5", today[0])
	}
	if today[0].CompletedAt.Valid {
		t.Errorf("assignment should be incomplete initially")
	}

	assignmentID := today[0].ID

	if err := q.MarkAssignmentComplete(ctx, assignmentID); err != nil {
		t.Fatalf("MarkAssignmentComplete: %v", err)
	}
	got, err := q.GetAssignment(ctx, assignmentID)
	if err != nil {
		t.Fatalf("GetAssignment: %v", err)
	}
	if !got.CompletedAt.Valid {
		t.Errorf("assignment should be complete after MarkAssignmentComplete")
	}
	if got.ChildID != sam.ID || got.Points != 5 {
		t.Errorf("GetAssignment = %+v, want child %d points 5", got, sam.ID)
	}

	monthStart := dateOf(t, 2026, time.June, 1)
	monthEnd := dateOf(t, 2026, time.July, 1)
	counts, err := q.GetCalendarCounts(ctx, db.GetCalendarCountsParams{
		ChildID:    sam.ID,
		MonthStart: monthStart,
		MonthEnd:   monthEnd,
	})
	if err != nil {
		t.Fatalf("GetCalendarCounts: %v", err)
	}
	if len(counts) != 1 {
		t.Fatalf("GetCalendarCounts returned %d rows, want 1", len(counts))
	}
	if counts[0].Total != 1 || counts[0].Done != 1 {
		t.Errorf("counts = total %d done %d, want 1/1", counts[0].Total, counts[0].Done)
	}

	detail, err := q.GetDayDetail(ctx, db.GetDayDetailParams{ChildID: sam.ID, DueDate: due})
	if err != nil {
		t.Fatalf("GetDayDetail: %v", err)
	}
	if len(detail) != 1 {
		t.Fatalf("GetDayDetail returned %d, want 1", len(detail))
	}
	if !detail[0].Completed || detail[0].Emoji != "🪥" {
		t.Errorf("GetDayDetail = %+v, want completed true emoji 🪥", detail[0])
	}

	if err := q.MarkAssignmentIncomplete(ctx, assignmentID); err != nil {
		t.Fatalf("MarkAssignmentIncomplete: %v", err)
	}
	got, err = q.GetAssignment(ctx, assignmentID)
	if err != nil {
		t.Fatalf("GetAssignment after incomplete: %v", err)
	}
	if got.CompletedAt.Valid {
		t.Errorf("assignment should be incomplete after MarkAssignmentIncomplete")
	}
}

func TestCreateAssignmentDedupes(t *testing.T) {
	st, ctx := setupStore(t)
	q := st.Queries()

	sam, err := q.GetChildBySlug(ctx, "sam")
	if err != nil {
		t.Fatalf("GetChildBySlug: %v", err)
	}
	bed := taskBySlug(t, st, ctx, "bed")

	due := dateOf(t, 2026, time.June, 4)
	params := db.CreateAssignmentParams{TaskID: bed, ChildID: sam.ID, DueDate: due}

	if err := q.CreateAssignment(ctx, params); err != nil {
		t.Fatalf("CreateAssignment first: %v", err)
	}
	if err := q.CreateAssignment(ctx, params); err != nil {
		t.Fatalf("CreateAssignment second (should be no-op): %v", err)
	}

	rows, err := q.GetTodayAssignments(ctx, db.GetTodayAssignmentsParams{ChildID: sam.ID, DueDate: due})
	if err != nil {
		t.Fatalf("GetTodayAssignments: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 assignment after dedupe, got %d", len(rows))
	}
}

func TestCatalogCRUD(t *testing.T) {
	st, ctx := setupStore(t)
	q := st.Queries()

	created, err := q.CreateTask(ctx, db.CreateTaskParams{
		Slug:   "vacuum",
		Title:  "Vacuum living room",
		Emoji:  "🧹",
		Points: 12,
		Active: true,
		Sort:   99,
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if created.Slug != "vacuum" || created.Points != 12 {
		t.Errorf("created = %+v", created)
	}

	updated, err := q.UpdateTask(ctx, db.UpdateTaskParams{
		ID:     created.ID,
		Title:  "Vacuum the whole house",
		Emoji:  "🧹",
		Points: 20,
		Active: false,
	})
	if err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if updated.Title != "Vacuum the whole house" || updated.Points != 20 || updated.Active {
		t.Errorf("updated = %+v", updated)
	}

	got, err := q.GetTask(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if got.Points != 20 {
		t.Errorf("GetTask points = %d, want 20", got.Points)
	}

	if err := q.DeleteTask(ctx, created.ID); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	if _, err := q.GetTask(ctx, created.ID); err == nil {
		t.Errorf("GetTask after delete should error")
	}
}

func TestRewardCRUD(t *testing.T) {
	st, ctx := setupStore(t)
	q := st.Queries()

	created, err := q.CreateReward(ctx, db.CreateRewardParams{
		Slug:   "park",
		Title:  "Trip to the park",
		Emoji:  "🏞️",
		Cost:   30,
		Tag:    "treat",
		Active: true,
		Sort:   99,
	})
	if err != nil {
		t.Fatalf("CreateReward: %v", err)
	}

	updated, err := q.UpdateReward(ctx, db.UpdateRewardParams{
		ID:     created.ID,
		Title:  "Big park trip",
		Emoji:  "🏞️",
		Cost:   45,
		Tag:    "social",
		Active: true,
	})
	if err != nil {
		t.Fatalf("UpdateReward: %v", err)
	}
	if updated.Cost != 45 || updated.Tag != "social" {
		t.Errorf("updated = %+v", updated)
	}

	got, err := q.GetReward(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetReward: %v", err)
	}
	if got.Title != "Big park trip" {
		t.Errorf("GetReward title = %q", got.Title)
	}

	if err := q.DeleteReward(ctx, created.ID); err != nil {
		t.Fatalf("DeleteReward: %v", err)
	}
	if _, err := q.GetReward(ctx, created.ID); err == nil {
		t.Errorf("GetReward after delete should error")
	}
}

func TestScheduleRules(t *testing.T) {
	st, ctx := setupStore(t)
	q := st.Queries()

	sam, err := q.GetChildBySlug(ctx, "sam")
	if err != nil {
		t.Fatalf("GetChildBySlug: %v", err)
	}
	// trash is not in sam's seeded schedule; add it on Saturday (6).
	trash := taskBySlug(t, st, ctx, "trash")

	if err := q.AddScheduleRule(ctx, db.AddScheduleRuleParams{ChildID: sam.ID, TaskID: trash, Weekday: 6}); err != nil {
		t.Fatalf("AddScheduleRule: %v", err)
	}
	// Idempotent.
	if err := q.AddScheduleRule(ctx, db.AddScheduleRuleParams{ChildID: sam.ID, TaskID: trash, Weekday: 6}); err != nil {
		t.Fatalf("AddScheduleRule again: %v", err)
	}

	if _, err := q.GetScheduleRule(ctx, db.GetScheduleRuleParams{ChildID: sam.ID, TaskID: trash, Weekday: 6}); err != nil {
		t.Fatalf("GetScheduleRule: %v", err)
	}

	if err := q.RemoveScheduleRule(ctx, db.RemoveScheduleRuleParams{ChildID: sam.ID, TaskID: trash, Weekday: 6}); err != nil {
		t.Fatalf("RemoveScheduleRule: %v", err)
	}
	if _, err := q.GetScheduleRule(ctx, db.GetScheduleRuleParams{ChildID: sam.ID, TaskID: trash, Weekday: 6}); err == nil {
		t.Errorf("GetScheduleRule after remove should error")
	}
}

func TestConfigRoundTrip(t *testing.T) {
	st, ctx := setupStore(t)
	q := st.Queries()

	if err := q.SetConfig(ctx, db.SetConfigParams{Key: "tz", Value: "America/Toronto"}); err != nil {
		t.Fatalf("SetConfig: %v", err)
	}
	v, err := q.GetConfig(ctx, "tz")
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	if v != "America/Toronto" {
		t.Errorf("GetConfig = %q, want America/Toronto", v)
	}

	if err := q.SetConfig(ctx, db.SetConfigParams{Key: "tz", Value: "UTC"}); err != nil {
		t.Fatalf("SetConfig upsert: %v", err)
	}
	v, err = q.GetConfig(ctx, "tz")
	if err != nil {
		t.Fatalf("GetConfig after upsert: %v", err)
	}
	if v != "UTC" {
		t.Errorf("GetConfig after upsert = %q, want UTC", v)
	}
}

// taskBySlug resolves a seeded catalog task slug to its id.
func taskBySlug(t *testing.T, st *Store, ctx context.Context, slug string) int64 {
	t.Helper()
	var id int64
	if err := st.Pool().QueryRow(ctx, "select id from tasks where slug = $1", slug).Scan(&id); err != nil {
		t.Fatalf("task by slug %q: %v", slug, err)
	}
	return id
}

// rewardBySlug resolves a seeded reward slug to its id.
func rewardBySlug(t *testing.T, st *Store, ctx context.Context, slug string) int64 {
	t.Helper()
	var id int64
	if err := st.Pool().QueryRow(ctx, "select id from rewards where slug = $1", slug).Scan(&id); err != nil {
		t.Fatalf("reward by slug %q: %v", slug, err)
	}
	return id
}
