package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/theepan/chorely/internal/domain"
	"github.com/theepan/chorely/internal/store/db"
)

// childProfile is the JSON shape for a child profile plus derived balance.
type childProfile struct {
	ID      int64  `json:"id"`
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	Initial string `json:"initial"`
	Age     int32  `json:"age"`
	Theme   string `json:"theme"`
	Balance int32  `json:"balance"`
}

// resolveChild loads the child named by the {slug} URL param. On an unknown
// slug it writes a 404 and returns ok=false; on any other error it writes a 500.
func (a *API) resolveChild(w http.ResponseWriter, r *http.Request) (db.Child, bool) {
	slug := chi.URLParam(r, "slug")
	child, err := a.store.Queries().GetChildBySlug(r.Context(), slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "child not found")
		} else {
			writeErr(w, http.StatusInternalServerError, "internal error")
		}
		return db.Child{}, false
	}
	return child, true
}

// handleChild serves GET /api/children/{slug}.
func (a *API) handleChild(w http.ResponseWriter, r *http.Request) {
	child, ok := a.resolveChild(w, r)
	if !ok {
		return
	}
	bal, err := a.store.Queries().GetChildBalance(r.Context(), child.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, childProfile{
		ID:      child.ID,
		Slug:    child.Slug,
		Name:    child.Name,
		Initial: child.Initial,
		Age:     child.Age,
		Theme:   child.Theme,
		Balance: bal,
	})
}

// todayTask is a single task row in the today summary.
type todayTask struct {
	AssignmentID int64  `json:"assignmentId"`
	Title        string `json:"title"`
	Emoji        string `json:"emoji"`
	Points       int32  `json:"points"`
	Completed    bool   `json:"completed"`
}

// todaySummary is the JSON shape returned by /today and by the toggle handler.
type todaySummary struct {
	Date        string       `json:"date"`
	Child       childProfile `json:"child"`
	Balance     int32        `json:"balance"`
	DoneCount   int          `json:"doneCount"`
	Total       int          `json:"total"`
	EarnedToday int32        `json:"earnedToday"`
	AllDone     bool         `json:"allDone"`
	Tasks       []todayTask  `json:"tasks"`
}

// buildTodaySummary assembles the today summary for child as of today's local
// date. It does NOT materialize; it reads whatever assignments already exist.
func (a *API) buildTodaySummary(ctx context.Context, child db.Child) (todaySummary, error) {
	today := domain.Today(a.loc)
	rows, err := a.store.Queries().GetTodayAssignments(ctx, db.GetTodayAssignmentsParams{
		ChildID: child.ID,
		DueDate: pgtype.Date{Time: today, Valid: true},
	})
	if err != nil {
		return todaySummary{}, err
	}

	bal, err := a.store.Queries().GetChildBalance(ctx, child.ID)
	if err != nil {
		return todaySummary{}, err
	}

	tasks := make([]todayTask, 0, len(rows))
	var doneCount int
	var earned int32
	for _, row := range rows {
		completed := row.CompletedAt.Valid
		if completed {
			doneCount++
			earned += row.Points
		}
		tasks = append(tasks, todayTask{
			AssignmentID: row.ID,
			Title:        row.Title,
			Emoji:        row.Emoji,
			Points:       row.Points,
			Completed:    completed,
		})
	}

	return todaySummary{
		Date: today.Format("2006-01-02"),
		Child: childProfile{
			ID:      child.ID,
			Slug:    child.Slug,
			Name:    child.Name,
			Initial: child.Initial,
			Age:     child.Age,
			Theme:   child.Theme,
			Balance: bal,
		},
		Balance:     bal,
		DoneCount:   doneCount,
		Total:       len(rows),
		EarnedToday: earned,
		AllDone:     len(rows) > 0 && doneCount == len(rows),
		Tasks:       tasks,
	}, nil
}

// handleToday serves GET /api/children/{slug}/today.
func (a *API) handleToday(w http.ResponseWriter, r *http.Request) {
	child, ok := a.resolveChild(w, r)
	if !ok {
		return
	}
	summary, err := a.buildTodaySummary(r.Context(), child)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

// handleToggle serves POST /api/children/{slug}/assignments/{id}/toggle. It
// flips the assignment's completion and returns the refreshed today summary.
func (a *API) handleToggle(w http.ResponseWriter, r *http.Request) {
	child, ok := a.resolveChild(w, r)
	if !ok {
		return
	}

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad assignment id")
		return
	}

	q := a.store.Queries()
	assignment, err := q.GetAssignment(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "assignment not found")
		} else {
			writeErr(w, http.StatusInternalServerError, "internal error")
		}
		return
	}

	// Ownership guard: the assignment must belong to this child. We return 404
	// (rather than 403) so a wrong slug cannot probe assignment existence.
	if assignment.ChildID != child.ID {
		writeErr(w, http.StatusNotFound, "assignment not found")
		return
	}

	if assignment.CompletedAt.Valid {
		err = q.MarkAssignmentIncomplete(r.Context(), id)
	} else {
		err = q.MarkAssignmentComplete(r.Context(), id)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	summary, err := a.buildTodaySummary(r.Context(), child)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

// calendarDay is one day in the month calendar.
type calendarDay struct {
	Date   string `json:"date"`
	Status string `json:"status"`
	Done   int    `json:"done"`
	Total  int    `json:"total"`
}

// handleCalendar serves GET /api/children/{slug}/calendar?month=YYYY-MM.
func (a *API) handleCalendar(w http.ResponseWriter, r *http.Request) {
	child, ok := a.resolveChild(w, r)
	if !ok {
		return
	}

	monthStart, err := parseMonth(r.URL.Query().Get("month"), a.loc)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad month")
		return
	}
	monthEnd := monthStart.AddDate(0, 1, 0)

	counts, err := a.store.Queries().GetCalendarCounts(r.Context(), db.GetCalendarCountsParams{
		ChildID:    child.ID,
		MonthStart: pgtype.Date{Time: monthStart, Valid: true},
		MonthEnd:   pgtype.Date{Time: monthEnd, Valid: true},
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	type dc struct{ done, total int }
	byDate := make(map[string]dc, len(counts))
	for _, c := range counts {
		// pgtype.Date carries the calendar date as a UTC-midnight time; format
		// the raw date component (do NOT convert into a.loc, which would shift it
		// to the previous local day).
		key := c.DueDate.Time.Format("2006-01-02")
		byDate[key] = dc{done: int(c.Done), total: int(c.Total)}
	}

	today := domain.Today(a.loc)
	days := make([]calendarDay, 0, 31)
	for cur := monthStart; cur.Before(monthEnd); cur = cur.AddDate(0, 0, 1) {
		key := cur.Format("2006-01-02")
		v := byDate[key]
		isFuture := cur.After(today)
		status := domain.ComputeDayStatus(v.total, v.done, isFuture)
		days = append(days, calendarDay{
			Date:   key,
			Status: status.String(),
			Done:   v.done,
			Total:  v.total,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"month": monthStart.Format("2006-01"),
		"days":  days,
	})
}

// handleCalendarDay serves GET /api/children/{slug}/calendar/{date}.
func (a *API) handleCalendarDay(w http.ResponseWriter, r *http.Request) {
	child, ok := a.resolveChild(w, r)
	if !ok {
		return
	}

	dateStr := chi.URLParam(r, "date")
	day, err := time.ParseInLocation("2006-01-02", dateStr, a.loc)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad date")
		return
	}

	detail, err := a.store.Queries().GetDayDetail(r.Context(), db.GetDayDetailParams{
		ChildID: child.ID,
		DueDate: pgtype.Date{Time: day, Valid: true},
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	type dayTask struct {
		Title     string `json:"title"`
		Emoji     string `json:"emoji"`
		Completed bool   `json:"completed"`
	}
	tasks := make([]dayTask, 0, len(detail))
	var done int
	for _, d := range detail {
		if d.Completed {
			done++
		}
		tasks = append(tasks, dayTask{Title: d.Title, Emoji: d.Emoji, Completed: d.Completed})
	}

	isFuture := day.After(domain.Today(a.loc))
	status := domain.ComputeDayStatus(len(detail), done, isFuture)

	writeJSON(w, http.StatusOK, map[string]any{
		"date":   day.Format("2006-01-02"),
		"status": status.String(),
		"done":   done,
		"total":  len(detail),
		"tasks":  tasks,
	})
}

// rewardItem is one reward in the child rewards list.
type rewardItem struct {
	ID         int64  `json:"id"`
	Slug       string `json:"slug"`
	Title      string `json:"title"`
	Emoji      string `json:"emoji"`
	Cost       int32  `json:"cost"`
	Tag        string `json:"tag"`
	Affordable bool   `json:"affordable"`
}

// handleChildRewards serves GET /api/children/{slug}/rewards.
func (a *API) handleChildRewards(w http.ResponseWriter, r *http.Request) {
	child, ok := a.resolveChild(w, r)
	if !ok {
		return
	}

	bal, err := a.store.Queries().GetChildBalance(r.Context(), child.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	rewards, err := a.store.Queries().ListRewards(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	items := make([]rewardItem, 0, len(rewards))
	for _, rw := range rewards {
		items = append(items, rewardItem{
			ID:         rw.ID,
			Slug:       rw.Slug,
			Title:      rw.Title,
			Emoji:      rw.Emoji,
			Cost:       rw.Cost,
			Tag:        rw.Tag,
			Affordable: bal >= rw.Cost,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"balance": bal,
		"rewards": items,
	})
}

// handleRedeem serves POST /api/children/{slug}/redeem with body {rewardId}.
func (a *API) handleRedeem(w http.ResponseWriter, r *http.Request) {
	child, ok := a.resolveChild(w, r)
	if !ok {
		return
	}

	var body struct {
		RewardID int64 `json:"rewardId"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	if body.RewardID == 0 {
		writeErr(w, http.StatusBadRequest, "rewardId required")
		return
	}

	q := a.store.Queries()
	reward, err := q.GetReward(r.Context(), body.RewardID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "reward not found")
		} else {
			writeErr(w, http.StatusInternalServerError, "internal error")
		}
		return
	}

	// Redeem atomically: lock the child row, re-check the balance, and insert the
	// redemption inside one transaction. This closes the TOCTOU window where two
	// concurrent redeems could both pass the affordability check and overdraw.
	tx, err := a.store.Pool().Begin(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer tx.Rollback(r.Context())

	tq := db.New(tx)

	// Lock the child row; concurrent redeems serialize behind this FOR UPDATE.
	if _, err := tq.LockChild(r.Context(), child.ID); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	bal, err := tq.GetChildBalance(r.Context(), child.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	if bal < reward.Cost {
		writeErr(w, http.StatusPaymentRequired, "not enough points")
		return
	}

	if err := tq.CreateRedemption(r.Context(), db.CreateRedemptionParams{
		ChildID:  child.ID,
		RewardID: reward.ID,
		Cost:     reward.Cost,
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	newBal, err := tq.GetChildBalance(r.Context(), child.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"balance": newBal})
}
