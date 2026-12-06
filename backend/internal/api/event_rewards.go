package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type rewardEventInput struct {
	Version  string `json:"version"`
	Name     string `json:"name"`
	Astrites int32  `json:"astrites"`
	Tuners   int32  `json:"tuners"`
	Green    int32  `json:"green"`
	Blue     int32  `json:"blue"`
	Purple   int32  `json:"purple"`
	Gold     int32  `json:"gold"`
}

type rewardEvent struct {
	ID int64 `json:"id"`
	rewardEventInput
}

type eventRewardRecordInput struct {
	EventID         int64  `json:"event_id"`
	Date            string `json:"date"`
	PlayerID        string `json:"player_id"`
	DurationMinutes *int32 `json:"duration_minutes"`
	Astrites        *int32 `json:"astrites"`
}

type eventRewardRecord struct {
	ID              int64     `json:"id"`
	EventID         int64     `json:"event_id"`
	Date            string    `json:"date"`
	PlayerID        string    `json:"player_id"`
	DurationMinutes int32     `json:"duration_minutes"`
	Astrites        int32     `json:"astrites"`
	CreatedByUserID int64     `json:"created_by_user_id"`
	CreatedAt       time.Time `json:"created_at"`
}

type eventRewardStats struct {
	EventID                int64    `json:"event_id"`
	RecordCount            int64    `json:"record_count"`
	AverageMinutes         float64  `json:"average_minutes"`
	ShortestMinutes        int32    `json:"shortest_minutes"`
	LongestMinutes         int32    `json:"longest_minutes"`
	ModeMinutes            string   `json:"mode_minutes"`
	SecondsPerAstrite      *float64 `json:"seconds_per_astrite"`
	MaterialAverageMinutes *float64 `json:"material_average_minutes"`
	MaterialSampleCount    int64    `json:"material_sample_count"`
}

var eventVersionPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,3})\.(0|[1-9][0-9]{0,3})(\.(0|[1-9][0-9]{0,3}))?$`)

const eventRewardRecordColumns = "id, event_id, date::text, player_id, duration_minutes, astrites, created_by_user_id, created_at"

func (a *API) handleRewardEvents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.withView(a.getRewardEvents)(w, r)
	case http.MethodPost:
		a.withEdit(a.createRewardEvent)(w, r)
	default:
		methodNotAllowed(w)
	}
}

func (a *API) getRewardEvents(w http.ResponseWriter, r *http.Request, _ authContext) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	rows, err := a.db.QueryContext(ctx, `
		SELECT id, version, name, astrites, tuners, green, blue, purple, gold
		FROM reward_events ORDER BY string_to_array(version, '.')::integer[] DESC, id DESC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "加载活动列表失败")
		return
	}
	defer rows.Close()

	events := []rewardEvent{}
	for rows.Next() {
		var event rewardEvent
		if err := rows.Scan(&event.ID, &event.Version, &event.Name, &event.Astrites, &event.Tuners, &event.Green, &event.Blue, &event.Purple, &event.Gold); err != nil {
			writeError(w, http.StatusInternalServerError, "加载活动列表失败")
			return
		}
		events = append(events, event)
	}
	if rows.Err() != nil {
		writeError(w, http.StatusInternalServerError, "加载活动列表失败")
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func readRewardEventInput(r *http.Request) (rewardEventInput, error) {
	var input rewardEventInput
	if err := readJSON(r, &input); err != nil {
		return input, err
	}

	input.Version = strings.TrimSpace(input.Version)
	input.Name = strings.TrimSpace(input.Name)
	if !eventVersionPattern.MatchString(input.Version) || input.Name == "" {
		return input, errors.New("请输入有效的版本号（如 3.8）和活动名称")
	}
	if strings.Count(input.Version, ".") == 2 {
		input.Version = strings.TrimSuffix(input.Version, ".0")
	}
	for _, quantity := range []int32{input.Astrites, input.Tuners, input.Green, input.Blue, input.Purple, input.Gold} {
		if quantity < 0 {
			return input, errors.New("奖励数量不能为负数")
		}
	}
	return input, nil
}

func (a *API) createRewardEvent(w http.ResponseWriter, r *http.Request, _ authContext) {
	input, err := readRewardEventInput(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	event := rewardEvent{rewardEventInput: input}
	err = a.db.QueryRowContext(ctx, `
		INSERT INTO reward_events (version, name, astrites, tuners, green, blue, purple, gold)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (version, name) DO NOTHING
		RETURNING id
	`, input.Version, input.Name, input.Astrites, input.Tuners, input.Green, input.Blue, input.Purple, input.Gold).Scan(&event.ID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusConflict, "该版本已存在同名活动")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "新增活动失败")
		return
	}
	writeJSON(w, http.StatusCreated, event)
}

func (a *API) updateRewardEvent(w http.ResponseWriter, r *http.Request, _ authContext) {
	if r.Method != http.MethodPut {
		methodNotAllowed(w)
		return
	}
	id, err := parseIDFromPath(r.URL.Path, "/api/reward-events/")
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "活动 ID 无效")
		return
	}
	input, err := readRewardEventInput(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "修改活动失败")
		return
	}
	defer tx.Rollback()

	// Lock the activity before reading records so concurrent submissions use a consistent reward limit.
	err = tx.QueryRowContext(ctx, "SELECT id FROM reward_events WHERE id = $1 FOR NO KEY UPDATE", id).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "活动不存在")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "修改活动失败")
		return
	}
	var highestRecorded int32
	err = tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(astrites), 0) FROM event_reward_records WHERE event_id = $1", id).Scan(&highestRecorded)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "修改活动失败")
		return
	}
	if input.Astrites < highestRecorded {
		writeError(w, http.StatusConflict, fmt.Sprintf("星声奖励不能低于已有录入的最高值（%d）", highestRecorded))
		return
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE reward_events SET version = $2, name = $3, astrites = $4, tuners = $5,
			green = $6, blue = $7, purple = $8, gold = $9
		WHERE id = $1
	`, id, input.Version, input.Name, input.Astrites, input.Tuners, input.Green, input.Blue, input.Purple, input.Gold)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		writeError(w, http.StatusConflict, "该版本已存在同名活动")
		return
	}
	if err != nil || tx.Commit() != nil {
		writeError(w, http.StatusInternalServerError, "修改活动失败")
		return
	}
	writeJSON(w, http.StatusOK, rewardEvent{ID: id, rewardEventInput: input})
}

func (a *API) handleEventRewardRecords(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.withView(a.getEventRewardRecords)(w, r)
	case http.MethodPost:
		a.withEdit(a.createEventRewardRecord)(w, r)
	default:
		methodNotAllowed(w)
	}
}

func (a *API) createEventRewardRecord(w http.ResponseWriter, r *http.Request, auth authContext) {
	var input eventRewardRecordInput
	if err := readJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.PlayerID = strings.TrimSpace(input.PlayerID)
	if err := validateDate(input.Date); err != nil {
		writeError(w, http.StatusBadRequest, "请输入有效的录入日期")
		return
	}
	if input.PlayerID == "" || input.EventID <= 0 || input.DurationMinutes == nil || *input.DurationMinutes <= 0 || input.Astrites == nil || *input.Astrites < 0 {
		writeError(w, http.StatusBadRequest, "请选择活动并填写玩家 ID、正整数分钟和实际获得的星声数量")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var record eventRewardRecord
	err := a.db.QueryRowContext(ctx, `
		INSERT INTO event_reward_records (event_id, date, player_id, duration_minutes, astrites, created_by_user_id)
		SELECT id, $2, $3, $4, $5, $6 FROM reward_events WHERE id = $1 AND astrites >= $5
		FOR SHARE
		RETURNING `+eventRewardRecordColumns,
		input.EventID, input.Date, input.PlayerID, *input.DurationMinutes, *input.Astrites, auth.UserID).
		Scan(&record.ID, &record.EventID, &record.Date, &record.PlayerID, &record.DurationMinutes, &record.Astrites, &record.CreatedByUserID, &record.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusBadRequest, "活动不存在或实际获得的星声超过活动奖励")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "录入失败")
		return
	}
	writeJSON(w, http.StatusCreated, record)
}

func eventRewardFilters(r *http.Request, filters *filterBuilder) bool {
	eventID, err := parseOptionalInt(r.URL.Query().Get("event_id"))
	if err != nil || (eventID != nil && *eventID <= 0) {
		return false
	}
	if eventID != nil {
		filters.add("event_id = %s", *eventID)
	}
	return true
}

func (a *API) getEventRewardRecords(w http.ResponseWriter, r *http.Request, _ authContext) {
	params, err := buildListQueryParams(r, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !eventRewardFilters(r, &params.Filters) {
		writeError(w, http.StatusBadRequest, "活动 ID 无效")
		return
	}
	response, err := queryListRecords(r.Context(), a.db, "event_reward_records", eventRewardRecordColumns, params, func(rows *sql.Rows) (eventRewardRecord, error) {
		var record eventRewardRecord
		err := rows.Scan(&record.ID, &record.EventID, &record.Date, &record.PlayerID, &record.DurationMinutes, &record.Astrites, &record.CreatedByUserID, &record.CreatedAt)
		return record, err
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "加载活动记录失败")
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (a *API) deleteEventRewardRecord(w http.ResponseWriter, r *http.Request, auth authContext) {
	if r.Method != http.MethodDelete {
		methodNotAllowed(w)
		return
	}
	id, err := parseIDFromPath(r.URL.Path, "/api/event-reward-records/")
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "记录 ID 无效")
		return
	}
	deleted, authErr, err := deleteByID(r.Context(), a.db, "event_reward_records", id, auth)
	switch {
	case authErr != nil:
		writeError(w, authErr.Status, authErr.Detail)
	case err != nil:
		writeError(w, http.StatusInternalServerError, "删除记录失败")
	case !deleted:
		writeError(w, http.StatusNotFound, "记录不存在")
	default:
		writeJSON(w, http.StatusOK, messageResponse{Message: "删除成功"})
	}
}

func (a *API) getEventRewardStats(w http.ResponseWriter, r *http.Request, _ authContext) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	filters, err := buildFilterBuilderFromRequest(r, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !eventRewardFilters(r, &filters) {
		writeError(w, http.StatusBadRequest, "活动 ID 无效")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	rows, err := a.db.QueryContext(ctx, `
		WITH filtered AS (
			SELECT event_id, duration_minutes, astrites FROM event_reward_records`+filters.whereClause()+`
		), frequencies AS (
			SELECT event_id, duration_minutes, COUNT(*) AS frequency,
				MAX(COUNT(*)) OVER (PARTITION BY event_id) AS max_frequency
			FROM filtered GROUP BY event_id, duration_minutes
		), modes AS (
			SELECT event_id, STRING_AGG(duration_minutes::text, ' / ' ORDER BY duration_minutes) AS mode_minutes
			FROM frequencies WHERE frequency = max_frequency AND frequency > 1 GROUP BY event_id
		)
		SELECT f.event_id, COUNT(*), AVG(f.duration_minutes)::double precision, MIN(f.duration_minutes), MAX(f.duration_minutes),
			COALESCE(m.mode_minutes, ''),
			SUM(f.duration_minutes)::double precision * 60 / NULLIF(SUM(f.astrites), 0),
			(AVG(f.duration_minutes) FILTER (WHERE f.astrites = e.astrites))::double precision,
			COUNT(*) FILTER (WHERE f.astrites = e.astrites)
		FROM filtered f JOIN reward_events e ON e.id = f.event_id
		LEFT JOIN modes m ON m.event_id = f.event_id
		GROUP BY f.event_id, m.mode_minutes
	`, filters.args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "加载活动统计失败")
		return
	}
	defer rows.Close()

	stats := []eventRewardStats{}
	for rows.Next() {
		var stat eventRewardStats
		if err := rows.Scan(&stat.EventID, &stat.RecordCount, &stat.AverageMinutes, &stat.ShortestMinutes,
			&stat.LongestMinutes, &stat.ModeMinutes, &stat.SecondsPerAstrite, &stat.MaterialAverageMinutes, &stat.MaterialSampleCount); err != nil {
			writeError(w, http.StatusInternalServerError, "加载活动统计失败")
			return
		}
		stats = append(stats, stat)
	}
	if rows.Err() != nil {
		writeError(w, http.StatusInternalServerError, "加载活动统计失败")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}
