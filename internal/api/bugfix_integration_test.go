//go:build integration

package api

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/theepan/chorely/internal/domain"
	"github.com/theepan/chorely/internal/store"
	"github.com/theepan/chorely/internal/store/db"
)

// TestBugA_PruneOrphanedFutureAssignments verifies that removing a schedule rule
// retracts already-materialized future/today UNCOMPLETED assignments for that
// task, while preserving completed history.
func TestBugA_PruneOrphanedFutureAssignments(t *testing.T) {
	a, st, srv, ctx := setup(t)
	q := st.Queries()

	sam, err := q.GetChildBySlug(ctx, "sam")
	if err != nil {
		t.Fatalf("GetChildBySlug: %v", err)
	}
	trash := taskID(t, st, ctx, "trash")

	// Clear any seeded rules for sam/trash so we control the scenario.
	if _, err := st.Pool().Exec(ctx, "delete from schedule_rules where child_id=$1 and task_id=$2", sam.ID, trash); err != nil {
		t.Fatalf("clear rules: %v", err)
	}
	if _, err := st.Pool().Exec(ctx, "delete from task_assignments where child_id=$1 and task_id=$2", sam.ID, trash); err != nil {
		t.Fatalf("clear assignments: %v", err)
	}

	today := domain.Today(a.loc)
	todayWeekday := int16(today.Weekday()) // 0=Sun..6=Sat

	// Add a rule for trash on today's weekday and materialize so a future/today
	// assignment exists for trash.
	if err := q.AddScheduleRule(ctx, db.AddScheduleRuleParams{
		ChildID: sam.ID, TaskID: trash, Weekday: todayWeekday,
	}); err != nil {
		t.Fatalf("AddScheduleRule: %v", err)
	}
	if _, err := a.mat.Materialize(ctx, a.horizonDays); err != nil {
		t.Fatalf("Materialize: %v", err)
	}

	countTrash := func() int {
		var n int
		if err := st.Pool().QueryRow(ctx,
			"select count(*) from task_assignments where child_id=$1 and task_id=$2 and due_date>=$3",
			sam.ID, trash, pgtype.Date{Time: today, Valid: true}).Scan(&n); err != nil {
			t.Fatalf("count trash: %v", err)
		}
		return n
	}
	if countTrash() == 0 {
		t.Fatalf("expected materialized future trash assignments, got 0")
	}

	// Seed a COMPLETED past assignment for trash that must be preserved. Use
	// yesterday so it is in the past (the prune only touches due_date >= today).
	yesterday := today.AddDate(0, 0, -1)
	if err := q.CreateAssignment(ctx, db.CreateAssignmentParams{
		TaskID: trash, ChildID: sam.ID, DueDate: pgtype.Date{Time: yesterday, Valid: true},
	}); err != nil {
		t.Fatalf("seed past assignment: %v", err)
	}
	if _, err := st.Pool().Exec(ctx,
		"update task_assignments set completed_at=now() where child_id=$1 and task_id=$2 and due_date=$3",
		sam.ID, trash, pgtype.Date{Time: yesterday, Valid: true}); err != nil {
		t.Fatalf("complete past assignment: %v", err)
	}

	// Also seed a COMPLETED future/today assignment for trash that must survive
	// (prune only deletes where completed_at is null).
	if err := q.CreateAssignment(ctx, db.CreateAssignmentParams{
		TaskID: trash, ChildID: sam.ID, DueDate: pgtype.Date{Time: today, Valid: true},
	}); err != nil {
		t.Fatalf("seed today assignment: %v", err)
	}
	if _, err := st.Pool().Exec(ctx,
		"update task_assignments set completed_at=now() where child_id=$1 and task_id=$2 and due_date=$3",
		sam.ID, trash, pgtype.Date{Time: today, Valid: true}); err != nil {
		t.Fatalf("complete today assignment: %v", err)
	}

	// Now remove the rule via the schedule/toggle handler (logged-in parent).
	client := loginAsParent(t, st, srv.URL, ctx)
	res := postJSONClient(t, client, srv.URL+"/api/parent/schedule/toggle", map[string]any{
		"childId": sam.ID, "taskId": trash, "weekday": todayWeekday,
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("schedule toggle (remove) status = %d, want 200", res.StatusCode)
	}
	res.Body.Close()

	// All FUTURE/today UNCOMPLETED trash assignments must be gone.
	var uncompletedFuture int
	if err := st.Pool().QueryRow(ctx,
		"select count(*) from task_assignments where child_id=$1 and task_id=$2 and due_date>=$3 and completed_at is null",
		sam.ID, trash, pgtype.Date{Time: today, Valid: true}).Scan(&uncompletedFuture); err != nil {
		t.Fatalf("count uncompleted future: %v", err)
	}
	if uncompletedFuture != 0 {
		t.Errorf("uncompleted future trash assignments = %d, want 0", uncompletedFuture)
	}

	// The completed past assignment must be preserved.
	var completedPast int
	if err := st.Pool().QueryRow(ctx,
		"select count(*) from task_assignments where child_id=$1 and task_id=$2 and due_date<$3 and completed_at is not null",
		sam.ID, trash, pgtype.Date{Time: today, Valid: true}).Scan(&completedPast); err != nil {
		t.Fatalf("count completed past: %v", err)
	}
	if completedPast != 1 {
		t.Errorf("completed past trash assignments = %d, want 1 (history preserved)", completedPast)
	}

	// The completed today assignment must also be preserved (completed history).
	var completedToday int
	if err := st.Pool().QueryRow(ctx,
		"select count(*) from task_assignments where child_id=$1 and task_id=$2 and due_date=$3 and completed_at is not null",
		sam.ID, trash, pgtype.Date{Time: today, Valid: true}).Scan(&completedToday); err != nil {
		t.Fatalf("count completed today: %v", err)
	}
	if completedToday != 1 {
		t.Errorf("completed today trash assignments = %d, want 1 (history preserved)", completedToday)
	}
}

// TestBugB_RedeemAtomic verifies the redeem guard never overdraws when balance
// equals cost exactly and two redeems race.
func TestBugB_RedeemAtomic(t *testing.T) {
	a, st, srv, ctx := setup(t)

	sam, err := st.Queries().GetChildBySlug(ctx, "sam")
	if err != nil {
		t.Fatalf("GetChildBySlug: %v", err)
	}
	tv30 := rewardID(t, st, ctx, "tv30") // cost 40

	// Set opening_points so balance == cost exactly. Clear any redemptions and
	// completed assignments so balance is purely opening_points.
	if _, err := st.Pool().Exec(ctx, "delete from redemptions where child_id=$1", sam.ID); err != nil {
		t.Fatalf("clear redemptions: %v", err)
	}
	if _, err := st.Pool().Exec(ctx, "update children set opening_points=40 where id=$1", sam.ID); err != nil {
		t.Fatalf("set opening_points: %v", err)
	}

	bal, err := st.Queries().GetChildBalance(ctx, sam.ID)
	if err != nil {
		t.Fatalf("GetChildBalance: %v", err)
	}
	if bal != 40 {
		t.Fatalf("setup balance = %d, want 40", bal)
	}

	// Fire two concurrent redeems; exactly one should succeed.
	var wg sync.WaitGroup
	var mu sync.Mutex
	var okCount, paidCount, otherCount int
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res := postJSONClient(t, http.DefaultClient, srv.URL+"/api/children/sam/redeem", map[string]any{"rewardId": tv30})
			defer res.Body.Close()
			mu.Lock()
			defer mu.Unlock()
			switch res.StatusCode {
			case http.StatusOK:
				okCount++
			case http.StatusPaymentRequired:
				paidCount++
			default:
				otherCount++
			}
		}()
	}
	wg.Wait()

	if otherCount != 0 {
		t.Fatalf("unexpected non-200/402 redeem responses: %d", otherCount)
	}
	if okCount != 1 {
		t.Errorf("successful redeems = %d, want exactly 1", okCount)
	}
	if paidCount != 1 {
		t.Errorf("402 redeems = %d, want exactly 1", paidCount)
	}

	// Balance must never go negative.
	finalBal, err := st.Queries().GetChildBalance(ctx, sam.ID)
	if err != nil {
		t.Fatalf("final GetChildBalance: %v", err)
	}
	if finalBal < 0 {
		t.Errorf("final balance = %d, must not be negative", finalBal)
	}
	if finalBal != 0 {
		t.Errorf("final balance = %d, want 0 (one redeem of cost 40 from balance 40)", finalBal)
	}

	_ = a
}

// TestBugC_DuplicateSlugConflict verifies a duplicate chore/reward name returns
// 409 instead of 500.
func TestBugC_DuplicateSlugConflict(t *testing.T) {
	_, st, srv, ctx := setup(t)
	client := loginAsParent(t, st, srv.URL, ctx)

	// First create succeeds.
	res := postJSONClient(t, client, srv.URL+"/api/parent/catalog", map[string]any{
		"title": "Polish the Spoons", "emoji": "🥄", "points": 5,
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("first catalog create status = %d, want 201", res.StatusCode)
	}
	res.Body.Close()

	// Second create whose title slugifies to the same slug -> 409.
	res = postJSONClient(t, client, srv.URL+"/api/parent/catalog", map[string]any{
		"title": "polish the spoons", "emoji": "🥄", "points": 7,
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate catalog create status = %d, want 409", res.StatusCode)
	}
	var errBody struct {
		Error string `json:"error"`
	}
	decodeBody(t, res.Body, &errBody)
	res.Body.Close()
	if errBody.Error == "" {
		t.Errorf("expected error message in 409 body, got empty")
	}

	// Same for rewards.
	res = postJSONClient(t, client, srv.URL+"/api/parent/rewards", map[string]any{
		"title": "Movie Night", "emoji": "🎬", "cost": 50, "tag": "treat",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("first reward create status = %d, want 201", res.StatusCode)
	}
	res.Body.Close()

	res = postJSONClient(t, client, srv.URL+"/api/parent/rewards", map[string]any{
		"title": "movie  night", "emoji": "🎬", "cost": 60, "tag": "treat",
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate reward create status = %d, want 409", res.StatusCode)
	}
	res.Body.Close()
}

// loginAsParent sets the parent PIN and returns a client holding the session
// cookie.
func loginAsParent(t *testing.T, st *store.Store, srvURL string, ctx context.Context) *http.Client {
	t.Helper()
	hash, err := HashPIN("4321")
	if err != nil {
		t.Fatalf("HashPIN: %v", err)
	}
	if err := st.Queries().SetConfig(ctx, db.SetConfigParams{Key: "pin_hash", Value: hash}); err != nil {
		t.Fatalf("SetConfig: %v", err)
	}
	client := &http.Client{Jar: newJar(t)}
	res := postJSONClient(t, client, srvURL+"/api/parent/login", map[string]any{"pin": "4321"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("parent login status = %d, want 200", res.StatusCode)
	}
	res.Body.Close()
	return client
}
