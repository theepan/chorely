//go:build integration

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/theepan/chorely/internal/domain"
	"github.com/theepan/chorely/internal/jobs"
	"github.com/theepan/chorely/internal/store"
	"github.com/theepan/chorely/internal/store/db"
)

const itestSchema = "chorely_api_itest"

// setup spins up an isolated schema, migrates it, and returns a wired API plus a
// running httptest server.
func setup(t *testing.T) (*API, *store.Store, *httptest.Server, context.Context) {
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

	loc, err := domain.LoadLocation("America/Toronto")
	if err != nil {
		st.Close()
		t.Fatalf("LoadLocation: %v", err)
	}
	auth := NewAuthService(st, []byte("itest-secret"), false, time.Hour)
	mat := jobs.NewMaterializer(st, loc)
	a := New(st, auth, mat, loc, 30)

	srv := httptest.NewServer(a.Routes())

	t.Cleanup(func() {
		srv.Close()
		_, _ = st.Pool().Exec(context.Background(), "drop schema if exists "+itestSchema+" cascade")
		st.Close()
	})

	return a, st, srv, ctx
}

func decodeBody(t *testing.T, body io.Reader, v any) {
	t.Helper()
	if err := json.NewDecoder(body).Decode(v); err != nil {
		t.Fatalf("decode body: %v", err)
	}
}

func taskID(t *testing.T, st *store.Store, ctx context.Context, slug string) int64 {
	t.Helper()
	var id int64
	if err := st.Pool().QueryRow(ctx, "select id from tasks where slug=$1", slug).Scan(&id); err != nil {
		t.Fatalf("task id %q: %v", slug, err)
	}
	return id
}

func rewardID(t *testing.T, st *store.Store, ctx context.Context, slug string) int64 {
	t.Helper()
	var id int64
	if err := st.Pool().QueryRow(ctx, "select id from rewards where slug=$1", slug).Scan(&id); err != nil {
		t.Fatalf("reward id %q: %v", slug, err)
	}
	return id
}

// seedTodayFor creates assignments for the given task slugs on today's local
// date for the named child and returns the child row.
func seedTodayFor(t *testing.T, st *store.Store, ctx context.Context, loc *time.Location, slug string, taskSlugs ...string) db.Child {
	t.Helper()
	child, err := st.Queries().GetChildBySlug(ctx, slug)
	if err != nil {
		t.Fatalf("GetChildBySlug: %v", err)
	}
	today := domain.Today(loc)
	for _, ts := range taskSlugs {
		if err := st.Queries().CreateAssignment(ctx, db.CreateAssignmentParams{
			TaskID:  taskID(t, st, ctx, ts),
			ChildID: child.ID,
			DueDate: pgtype.Date{Time: today, Valid: true},
		}); err != nil {
			t.Fatalf("CreateAssignment: %v", err)
		}
	}
	return child
}

func TestTodayAndToggle(t *testing.T) {
	a, st, srv, ctx := setup(t)

	sam := seedTodayFor(t, st, ctx, a.loc, "sam", "bed", "hw") // 5 + 15

	// GET today.
	res, err := http.Get(srv.URL + "/api/children/sam/today")
	if err != nil {
		t.Fatalf("GET today: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("today status = %d, want 200", res.StatusCode)
	}
	var summary todaySummary
	decodeBody(t, res.Body, &summary)
	res.Body.Close()
	if summary.Total != 2 || summary.DoneCount != 0 || summary.Balance != 0 {
		t.Fatalf("summary = %+v, want total 2 done 0 balance 0", summary)
	}
	if len(summary.Tasks) != 2 {
		t.Fatalf("tasks = %d, want 2", len(summary.Tasks))
	}

	// Toggle the first task complete.
	toggleID := summary.Tasks[0].AssignmentID
	res, err = http.Post(srv.URL+"/api/children/sam/assignments/"+itoa(toggleID)+"/toggle", "application/json", nil)
	if err != nil {
		t.Fatalf("POST toggle: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("toggle status = %d, want 200", res.StatusCode)
	}
	var after todaySummary
	decodeBody(t, res.Body, &after)
	res.Body.Close()
	if after.DoneCount != 1 {
		t.Errorf("doneCount = %d, want 1", after.DoneCount)
	}
	wantBal := summary.Tasks[0].Points
	if after.Balance != wantBal {
		t.Errorf("balance after toggle = %d, want %d", after.Balance, wantBal)
	}
	if after.EarnedToday != wantBal {
		t.Errorf("earnedToday = %d, want %d", after.EarnedToday, wantBal)
	}

	// Toggle back to incomplete restores balance.
	res, _ = http.Post(srv.URL+"/api/children/sam/assignments/"+itoa(toggleID)+"/toggle", "application/json", nil)
	decodeBody(t, res.Body, &after)
	res.Body.Close()
	if after.DoneCount != 0 || after.Balance != 0 {
		t.Errorf("after re-toggle = done %d balance %d, want 0/0", after.DoneCount, after.Balance)
	}

	// Ownership guard: alex cannot toggle sam's assignment -> 404.
	_ = sam
	res, _ = http.Post(srv.URL+"/api/children/alex/assignments/"+itoa(toggleID)+"/toggle", "application/json", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("cross-child toggle status = %d, want 404", res.StatusCode)
	}
	res.Body.Close()

	// Unknown child -> 404.
	res, _ = http.Get(srv.URL + "/api/children/nobody/today")
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("unknown child status = %d, want 404", res.StatusCode)
	}
	res.Body.Close()
}

func TestCalendar(t *testing.T) {
	a, st, srv, ctx := setup(t)
	seedTodayFor(t, st, ctx, a.loc, "sam", "bed")

	today := domain.Today(a.loc)
	month := today.Format("2006-01")

	res, err := http.Get(srv.URL + "/api/children/sam/calendar?month=" + month)
	if err != nil {
		t.Fatalf("GET calendar: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("calendar status = %d, want 200", res.StatusCode)
	}
	var cal struct {
		Month string        `json:"month"`
		Days  []calendarDay `json:"days"`
	}
	decodeBody(t, res.Body, &cal)
	res.Body.Close()

	// Days count equals number of days in the month.
	firstNext := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, a.loc).AddDate(0, 1, 0)
	wantDays := int(firstNext.Sub(time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, a.loc)).Hours() / 24)
	if len(cal.Days) != wantDays {
		t.Fatalf("days = %d, want %d", len(cal.Days), wantDays)
	}

	// Today should be red (1 assigned, 0 done) and not future.
	todayKey := today.Format("2006-01-02")
	var found bool
	for _, d := range cal.Days {
		if d.Date == todayKey {
			found = true
			if d.Total != 1 || d.Done != 0 || d.Status != "red" {
				t.Errorf("today cell = %+v, want total 1 done 0 status red", d)
			}
		}
	}
	if !found {
		t.Errorf("today %q not in calendar", todayKey)
	}

	// Day detail for today.
	res, _ = http.Get(srv.URL + "/api/children/sam/calendar/" + todayKey)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("day detail status = %d, want 200", res.StatusCode)
	}
	var detail struct {
		Status string `json:"status"`
		Total  int    `json:"total"`
		Tasks  []struct {
			Title     string `json:"title"`
			Completed bool   `json:"completed"`
		} `json:"tasks"`
	}
	decodeBody(t, res.Body, &detail)
	res.Body.Close()
	if detail.Total != 1 || len(detail.Tasks) != 1 {
		t.Errorf("day detail = %+v, want total 1 with 1 task", detail)
	}
}

func TestRewardsAndRedeem(t *testing.T) {
	a, st, srv, ctx := setup(t)
	sam := seedTodayFor(t, st, ctx, a.loc, "sam", "hw") // 15 points available

	// Rewards list shows affordability against balance 0.
	res, _ := http.Get(srv.URL + "/api/children/sam/rewards")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("rewards status = %d, want 200", res.StatusCode)
	}
	var rwResp struct {
		Balance int32        `json:"balance"`
		Rewards []rewardItem `json:"rewards"`
	}
	decodeBody(t, res.Body, &rwResp)
	res.Body.Close()
	if rwResp.Balance != 0 || len(rwResp.Rewards) != 8 {
		t.Fatalf("rewards resp balance %d count %d, want 0/8", rwResp.Balance, len(rwResp.Rewards))
	}
	for _, rw := range rwResp.Rewards {
		if rw.Affordable {
			t.Errorf("reward %q affordable at balance 0", rw.Slug)
		}
	}

	tv30 := rewardID(t, st, ctx, "tv30") // cost 40

	// Redeem with insufficient balance -> 402.
	res = postJSON(t, srv.URL+"/api/children/sam/redeem", map[string]any{"rewardId": tv30}, nil)
	if res.StatusCode != http.StatusPaymentRequired {
		t.Fatalf("redeem (broke) status = %d, want 402", res.StatusCode)
	}
	res.Body.Close()

	// Earn points: complete hw (15) is not enough for tv30 (40). Boost opening.
	if _, err := st.Pool().Exec(ctx, "update children set opening_points = 100 where id=$1", sam.ID); err != nil {
		t.Fatalf("bump opening: %v", err)
	}

	res = postJSON(t, srv.URL+"/api/children/sam/redeem", map[string]any{"rewardId": tv30}, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("redeem (rich) status = %d, want 200", res.StatusCode)
	}
	var redeemResp struct {
		Balance int32 `json:"balance"`
	}
	decodeBody(t, res.Body, &redeemResp)
	res.Body.Close()
	if redeemResp.Balance != 60 {
		t.Errorf("balance after redeem = %d, want 60", redeemResp.Balance)
	}
}

func TestParentFlow(t *testing.T) {
	a, st, srv, ctx := setup(t)

	// Set the parent PIN.
	hash, err := HashPIN("4321")
	if err != nil {
		t.Fatalf("HashPIN: %v", err)
	}
	if err := st.Queries().SetConfig(ctx, db.SetConfigParams{Key: "pin_hash", Value: hash}); err != nil {
		t.Fatalf("SetConfig: %v", err)
	}

	// Protected route without cookie -> 401.
	res, _ := http.Get(srv.URL + "/api/parent/schedule")
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("schedule (no cookie) status = %d, want 401", res.StatusCode)
	}
	res.Body.Close()

	// Login with a client that retains cookies.
	jarClient := &http.Client{Jar: newJar(t)}

	res = postJSONClient(t, jarClient, srv.URL+"/api/parent/login", map[string]any{"pin": "4321"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d, want 200", res.StatusCode)
	}
	res.Body.Close()

	// Wrong PIN -> 401 (separate client).
	res = postJSONClient(t, &http.Client{Jar: newJar(t)}, srv.URL+"/api/parent/login", map[string]any{"pin": "0000"})
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("login wrong pin status = %d, want 401", res.StatusCode)
	}
	res.Body.Close()

	// Protected route with cookie -> 200.
	res, _ = jarClient.Get(srv.URL + "/api/parent/schedule")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("schedule (cookie) status = %d, want 200", res.StatusCode)
	}
	var sched struct {
		Rules    []scheduleRuleDTO `json:"rules"`
		Children []childDTO        `json:"children"`
		Tasks    []taskDTO         `json:"tasks"`
	}
	decodeBody(t, res.Body, &sched)
	res.Body.Close()
	if len(sched.Children) != 2 || len(sched.Tasks) != 12 || len(sched.Rules) != 61 {
		t.Fatalf("schedule = %d children %d tasks %d rules, want 2/12/61",
			len(sched.Children), len(sched.Tasks), len(sched.Rules))
	}

	// Schedule toggle: add trash on Saturday for sam (not seeded), then verify it
	// appears and re-materialization ran (no error).
	sam, _ := st.Queries().GetChildBySlug(ctx, "sam")
	trash := taskID(t, st, ctx, "trash")
	beforeCount := len(sched.Rules)

	res = postJSONClient(t, jarClient, srv.URL+"/api/parent/schedule/toggle", map[string]any{
		"childId": sam.ID, "taskId": trash, "weekday": 6,
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("schedule toggle status = %d, want 200", res.StatusCode)
	}
	var toggled struct {
		Rules []scheduleRuleDTO `json:"rules"`
	}
	decodeBody(t, res.Body, &toggled)
	res.Body.Close()
	if len(toggled.Rules) != beforeCount+1 {
		t.Errorf("rules after add = %d, want %d", len(toggled.Rules), beforeCount+1)
	}

	// Bad weekday -> 400.
	res = postJSONClient(t, jarClient, srv.URL+"/api/parent/schedule/toggle", map[string]any{
		"childId": sam.ID, "taskId": trash, "weekday": 9,
	})
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("bad weekday status = %d, want 400", res.StatusCode)
	}
	res.Body.Close()

	// Catalog CRUD round-trip.
	res = postJSONClient(t, jarClient, srv.URL+"/api/parent/catalog", map[string]any{
		"title": "Wash the car", "emoji": "🚗", "points": 25,
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("catalog create status = %d, want 201", res.StatusCode)
	}
	var newTask taskDTO
	decodeBody(t, res.Body, &newTask)
	res.Body.Close()
	if newTask.Slug != "wash-the-car" || newTask.Points != 25 || !newTask.Active {
		t.Errorf("created task = %+v", newTask)
	}

	res = putJSONClient(t, jarClient, srv.URL+"/api/parent/catalog/"+itoa(newTask.ID), map[string]any{
		"title": "Wash both cars", "emoji": "🚗", "points": 30, "active": false,
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("catalog update status = %d, want 200", res.StatusCode)
	}
	var updTask taskDTO
	decodeBody(t, res.Body, &updTask)
	res.Body.Close()
	if updTask.Points != 30 || updTask.Active {
		t.Errorf("updated task = %+v", updTask)
	}

	res = deleteClient(t, jarClient, srv.URL+"/api/parent/catalog/"+itoa(newTask.ID))
	if res.StatusCode != http.StatusOK {
		t.Errorf("catalog delete status = %d, want 200", res.StatusCode)
	}
	res.Body.Close()

	// Reward CRUD round-trip.
	res = postJSONClient(t, jarClient, srv.URL+"/api/parent/rewards", map[string]any{
		"title": "Zoo trip", "emoji": "🦁", "cost": 150, "tag": "treat",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("reward create status = %d, want 201", res.StatusCode)
	}
	var newReward rewardDTO
	decodeBody(t, res.Body, &newReward)
	res.Body.Close()
	if newReward.Slug != "zoo-trip" || newReward.Cost != 150 {
		t.Errorf("created reward = %+v", newReward)
	}

	res = putJSONClient(t, jarClient, srv.URL+"/api/parent/rewards/"+itoa(newReward.ID), map[string]any{
		"title": "Big zoo trip", "emoji": "🦁", "cost": 175, "tag": "social", "active": true,
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("reward update status = %d, want 200", res.StatusCode)
	}
	res.Body.Close()

	res = deleteClient(t, jarClient, srv.URL+"/api/parent/rewards/"+itoa(newReward.ID))
	if res.StatusCode != http.StatusOK {
		t.Errorf("reward delete status = %d, want 200", res.StatusCode)
	}
	res.Body.Close()

	// Logout clears the cookie.
	res = postJSONClient(t, jarClient, srv.URL+"/api/parent/logout", nil)
	if res.StatusCode != http.StatusOK {
		t.Errorf("logout status = %d, want 200", res.StatusCode)
	}
	res.Body.Close()

	_ = a
}

// --- small HTTP helpers ---

func newJar(t *testing.T) *cookiejar.Jar {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New: %v", err)
	}
	return jar
}

func itoa(n int64) string {
	return jsonNumber(n)
}

func jsonNumber(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func postJSON(t *testing.T, url string, body any, _ any) *http.Response {
	t.Helper()
	return postJSONClient(t, http.DefaultClient, url, body)
}

func postJSONClient(t *testing.T, c *http.Client, url string, body any) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode: %v", err)
		}
	}
	res, err := c.Post(url, "application/json", &buf)
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return res
}

func putJSONClient(t *testing.T, c *http.Client, url string, body any) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		t.Fatalf("encode: %v", err)
	}
	req, err := http.NewRequest(http.MethodPut, url, &buf)
	if err != nil {
		t.Fatalf("new PUT: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.Do(req)
	if err != nil {
		t.Fatalf("PUT %s: %v", url, err)
	}
	return res
}

func deleteClient(t *testing.T, c *http.Client, url string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		t.Fatalf("new DELETE: %v", err)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatalf("DELETE %s: %v", url, err)
	}
	return res
}
