package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/theepan/chorely/internal/domain"
	"github.com/theepan/chorely/internal/store/db"
)

// scheduleRuleDTO is the JSON shape for a schedule rule in the parent schedule
// view.
type scheduleRuleDTO struct {
	ChildID int64 `json:"childId"`
	TaskID  int64 `json:"taskId"`
	Weekday int16 `json:"weekday"`
}

// childDTO is a child summary in the parent schedule view.
type childDTO struct {
	ID            int64  `json:"id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Initial       string `json:"initial"`
	Age           int32  `json:"age"`
	Theme         string `json:"theme"`
	OpeningPoints int32  `json:"openingPoints"`
}

func toChildDTO(c db.Child) childDTO {
	return childDTO{
		ID:            c.ID,
		Slug:          c.Slug,
		Name:          c.Name,
		Initial:       c.Initial,
		Age:           c.Age,
		Theme:         c.Theme,
		OpeningPoints: c.OpeningPoints,
	}
}

// taskDTO is a catalog task as returned to the parent.
type taskDTO struct {
	ID     int64  `json:"id"`
	Slug   string `json:"slug"`
	Title  string `json:"title"`
	Emoji  string `json:"emoji"`
	Points int32  `json:"points"`
	Active bool   `json:"active"`
	Sort   int32  `json:"sort"`
}

func toTaskDTO(t db.Task) taskDTO {
	return taskDTO{
		ID:     t.ID,
		Slug:   t.Slug,
		Title:  t.Title,
		Emoji:  t.Emoji,
		Points: t.Points,
		Active: t.Active,
		Sort:   t.Sort,
	}
}

// rewardDTO is a reward as returned to the parent.
type rewardDTO struct {
	ID     int64  `json:"id"`
	Slug   string `json:"slug"`
	Title  string `json:"title"`
	Emoji  string `json:"emoji"`
	Cost   int32  `json:"cost"`
	Tag    string `json:"tag"`
	Active bool   `json:"active"`
	Sort   int32  `json:"sort"`
}

func toRewardDTO(r db.Reward) rewardDTO {
	return rewardDTO{
		ID:     r.ID,
		Slug:   r.Slug,
		Title:  r.Title,
		Emoji:  r.Emoji,
		Cost:   r.Cost,
		Tag:    r.Tag,
		Active: r.Active,
		Sort:   r.Sort,
	}
}

// listRules loads all schedule rules as DTOs.
func (a *API) listRules(ctx context.Context) ([]scheduleRuleDTO, error) {
	rules, err := a.store.Queries().ListScheduleRules(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]scheduleRuleDTO, 0, len(rules))
	for _, r := range rules {
		out = append(out, scheduleRuleDTO{ChildID: r.ChildID, TaskID: r.TaskID, Weekday: r.Weekday})
	}
	return out, nil
}

// handleSchedule serves GET /api/parent/schedule.
func (a *API) handleSchedule(w http.ResponseWriter, r *http.Request) {
	q := a.store.Queries()

	rules, err := a.listRules(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	children, err := q.ListChildren(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	childDTOs := make([]childDTO, 0, len(children))
	for _, c := range children {
		childDTOs = append(childDTOs, toChildDTO(c))
	}

	tasks, err := q.ListTasks(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	taskDTOs := make([]taskDTO, 0, len(tasks))
	for _, t := range tasks {
		taskDTOs = append(taskDTOs, toTaskDTO(t))
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"rules":    rules,
		"children": childDTOs,
		"tasks":    taskDTOs,
	})
}

// handleScheduleToggle serves POST /api/parent/schedule/toggle. It adds or
// removes a (child, task, weekday) rule, re-materializes the horizon, and
// returns the updated rules list.
func (a *API) handleScheduleToggle(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ChildID int64 `json:"childId"`
		TaskID  int64 `json:"taskId"`
		Weekday int16 `json:"weekday"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	if body.ChildID == 0 || body.TaskID == 0 {
		writeErr(w, http.StatusBadRequest, "childId and taskId required")
		return
	}
	if body.Weekday < 0 || body.Weekday > 6 {
		writeErr(w, http.StatusBadRequest, "weekday must be 0..6")
		return
	}

	q := a.store.Queries()
	_, err := q.GetScheduleRule(r.Context(), db.GetScheduleRuleParams{
		ChildID: body.ChildID,
		TaskID:  body.TaskID,
		Weekday: body.Weekday,
	})
	switch {
	case err == nil:
		// Rule exists -> remove it.
		if err := q.RemoveScheduleRule(r.Context(), db.RemoveScheduleRuleParams{
			ChildID: body.ChildID,
			TaskID:  body.TaskID,
			Weekday: body.Weekday,
		}); err != nil {
			writeErr(w, http.StatusInternalServerError, "internal error")
			return
		}
	case errors.Is(err, pgx.ErrNoRows):
		// Rule absent -> add it.
		if err := q.AddScheduleRule(r.Context(), db.AddScheduleRuleParams{
			ChildID: body.ChildID,
			TaskID:  body.TaskID,
			Weekday: body.Weekday,
		}); err != nil {
			writeErr(w, http.StatusInternalServerError, "internal error")
			return
		}
	default:
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Re-materialize so today/calendar reflect the change. Adding a rule fills in
	// upcoming dates.
	if _, err := a.mat.Materialize(r.Context(), a.horizonDays); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Prune already-materialized future/today assignments that no longer match
	// any current rule (e.g. the rule we just removed). Completed history is
	// preserved by the query's completed_at is null guard.
	today := domain.Today(a.loc)
	if _, err := q.PruneOrphanedFutureAssignments(r.Context(), db.PruneOrphanedFutureAssignmentsParams{
		ChildID: body.ChildID,
		DueDate: pgtype.Date{Time: today, Valid: true},
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}

	rules, err := a.listRules(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": rules})
}

// handleChildrenList serves GET /api/parent/children.
func (a *API) handleChildrenList(w http.ResponseWriter, r *http.Request) {
	children, err := a.store.Queries().ListChildren(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	out := make([]childDTO, 0, len(children))
	for _, c := range children {
		out = append(out, toChildDTO(c))
	}
	writeJSON(w, http.StatusOK, map[string]any{"children": out})
}

// handleChildCreate serves POST /api/parent/children.
func (a *API) handleChildCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug          string `json:"slug"`
		Name          string `json:"name"`
		Initial       string `json:"initial"`
		Age           int32  `json:"age"`
		Theme         string `json:"theme"`
		OpeningPoints int32  `json:"openingPoints"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		writeErr(w, http.StatusBadRequest, "name required")
		return
	}
	slug := body.Slug
	if slug == "" {
		slug = slugify(body.Name)
	}
	if slug == "" {
		writeErr(w, http.StatusBadRequest, "could not derive slug from name")
		return
	}

	created, err := a.store.Queries().CreateChild(r.Context(), db.CreateChildParams{
		Slug:          slug,
		Name:          body.Name,
		Initial:       firstInitial(body.Initial, body.Name),
		Age:           body.Age,
		Theme:         themeOrDefault(body.Theme),
		OpeningPoints: body.OpeningPoints,
	})
	if err != nil {
		if isUniqueViolation(err) {
			writeErr(w, http.StatusConflict, "a kid with that name already exists")
			return
		}
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, toChildDTO(created))
}

// handleChildUpdate serves PUT /api/parent/children/{id}.
func (a *API) handleChildUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad id")
		return
	}
	var body struct {
		Name          string `json:"name"`
		Initial       string `json:"initial"`
		Age           int32  `json:"age"`
		Theme         string `json:"theme"`
		OpeningPoints int32  `json:"openingPoints"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		writeErr(w, http.StatusBadRequest, "name required")
		return
	}

	updated, err := a.store.Queries().UpdateChild(r.Context(), db.UpdateChildParams{
		ID:            id,
		Name:          body.Name,
		Initial:       firstInitial(body.Initial, body.Name),
		Age:           body.Age,
		Theme:         themeOrDefault(body.Theme),
		OpeningPoints: body.OpeningPoints,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "kid not found")
		} else {
			writeErr(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, toChildDTO(updated))
}

// handleChildDelete serves DELETE /api/parent/children/{id}. The child's
// schedule rules, assignments, and redemptions cascade away with them.
func (a *API) handleChildDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad id")
		return
	}
	if err := a.store.Queries().DeleteChild(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func firstInitial(initial, name string) string {
	initial = strings.TrimSpace(initial)
	if initial != "" {
		return strings.ToUpper(string([]rune(initial)[0]))
	}
	for _, r := range strings.TrimSpace(name) {
		return strings.ToUpper(string(r))
	}
	return ""
}

func themeOrDefault(theme string) string {
	theme = strings.TrimSpace(theme)
	if theme == "" {
		return "coral"
	}
	return theme
}

// handleCatalogList serves GET /api/parent/catalog.
func (a *API) handleCatalogList(w http.ResponseWriter, r *http.Request) {
	tasks, err := a.store.Queries().ListTasks(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	out := make([]taskDTO, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, toTaskDTO(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": out})
}

// handleCatalogCreate serves POST /api/parent/catalog.
func (a *API) handleCatalogCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug   string `json:"slug"`
		Title  string `json:"title"`
		Emoji  string `json:"emoji"`
		Points int32  `json:"points"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	if body.Title == "" {
		writeErr(w, http.StatusBadRequest, "title required")
		return
	}
	slug := body.Slug
	if slug == "" {
		slug = slugify(body.Title)
	}
	if slug == "" {
		writeErr(w, http.StatusBadRequest, "could not derive slug from title")
		return
	}

	created, err := a.store.Queries().CreateTask(r.Context(), db.CreateTaskParams{
		Slug:   slug,
		Title:  body.Title,
		Emoji:  body.Emoji,
		Points: body.Points,
		Active: true,
		Sort:   0,
	})
	if err != nil {
		if isUniqueViolation(err) {
			writeErr(w, http.StatusConflict, "a chore with that name already exists")
			return
		}
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, toTaskDTO(created))
}

// handleCatalogUpdate serves PUT /api/parent/catalog/{id}.
func (a *API) handleCatalogUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad id")
		return
	}
	var body struct {
		Title  string `json:"title"`
		Emoji  string `json:"emoji"`
		Points int32  `json:"points"`
		Active bool   `json:"active"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	if body.Title == "" {
		writeErr(w, http.StatusBadRequest, "title required")
		return
	}

	updated, err := a.store.Queries().UpdateTask(r.Context(), db.UpdateTaskParams{
		ID:     id,
		Title:  body.Title,
		Emoji:  body.Emoji,
		Points: body.Points,
		Active: body.Active,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "task not found")
		} else {
			writeErr(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, toTaskDTO(updated))
}

// handleCatalogDelete serves DELETE /api/parent/catalog/{id}.
func (a *API) handleCatalogDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad id")
		return
	}
	if err := a.store.Queries().DeleteTask(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleRewardsList serves GET /api/parent/rewards.
func (a *API) handleRewardsList(w http.ResponseWriter, r *http.Request) {
	rewards, err := a.store.Queries().ListRewards(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	out := make([]rewardDTO, 0, len(rewards))
	for _, rw := range rewards {
		out = append(out, toRewardDTO(rw))
	}
	writeJSON(w, http.StatusOK, map[string]any{"rewards": out})
}

// handleRewardsCreate serves POST /api/parent/rewards.
func (a *API) handleRewardsCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug  string `json:"slug"`
		Title string `json:"title"`
		Emoji string `json:"emoji"`
		Cost  int32  `json:"cost"`
		Tag   string `json:"tag"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	if body.Title == "" {
		writeErr(w, http.StatusBadRequest, "title required")
		return
	}
	slug := body.Slug
	if slug == "" {
		slug = slugify(body.Title)
	}
	if slug == "" {
		writeErr(w, http.StatusBadRequest, "could not derive slug from title")
		return
	}

	created, err := a.store.Queries().CreateReward(r.Context(), db.CreateRewardParams{
		Slug:   slug,
		Title:  body.Title,
		Emoji:  body.Emoji,
		Cost:   body.Cost,
		Tag:    body.Tag,
		Active: true,
		Sort:   0,
	})
	if err != nil {
		if isUniqueViolation(err) {
			writeErr(w, http.StatusConflict, "a reward with that name already exists")
			return
		}
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, toRewardDTO(created))
}

// handleRewardsUpdate serves PUT /api/parent/rewards/{id}.
func (a *API) handleRewardsUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad id")
		return
	}
	var body struct {
		Title  string `json:"title"`
		Emoji  string `json:"emoji"`
		Cost   int32  `json:"cost"`
		Tag    string `json:"tag"`
		Active bool   `json:"active"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	if body.Title == "" {
		writeErr(w, http.StatusBadRequest, "title required")
		return
	}

	updated, err := a.store.Queries().UpdateReward(r.Context(), db.UpdateRewardParams{
		ID:     id,
		Title:  body.Title,
		Emoji:  body.Emoji,
		Cost:   body.Cost,
		Tag:    body.Tag,
		Active: body.Active,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "reward not found")
		} else {
			writeErr(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, toRewardDTO(updated))
}

// handleRewardsDelete serves DELETE /api/parent/rewards/{id}.
func (a *API) handleRewardsDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad id")
		return
	}
	if err := a.store.Queries().DeleteReward(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// isUniqueViolation reports whether err is a PostgreSQL unique-constraint
// violation (SQLSTATE 23505), e.g. a duplicate slug on insert.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
