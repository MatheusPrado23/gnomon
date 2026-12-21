package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"apontador/internal/domain"
)

// Store implements tracker.Repository by structural typing; this package does
// not import tracker (the conformance is checked in tests).

// ErrNotFound reports a timer or segment that does not exist in the database.
var ErrNotFound = errors.New("not found")

const heartbeatKey = "heartbeat_at"

// Instants are stored as Unix seconds UTC (ADR-0003).

func toUnix(t time.Time) int64 {
	return t.UTC().Unix()
}

func fromUnix(n int64) time.Time {
	return time.Unix(n, 0).UTC()
}

// nullUnix maps the zero time to NULL.
func nullUnix(t time.Time) sql.NullInt64 {
	if t.IsZero() {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: toUnix(t), Valid: true}
}

// EnsureCard records the card if it does not exist yet; an existing card is
// left untouched.
func (s *Store) EnsureCard(ctx context.Context, key domain.CardKey, at time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO cards (key, created_at) VALUES (?, ?) ON CONFLICT(key) DO NOTHING`,
		string(key), toUnix(at))
	if err != nil {
		return fmt.Errorf("ensure card %s: %w", key, err)
	}
	return nil
}

// ActiveTimer returns the running or paused timer with its segments ordered
// by start, or nil, nil if there is none.
func (s *Store) ActiveTimer(ctx context.Context) (*domain.Timer, error) {
	var active *domain.Timer
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var (
			t        domain.Timer
			key      string
			status   string
			started  int64
			finished sql.NullInt64
		)
		err := tx.QueryRowContext(ctx,
			`SELECT id, card_key, status, started_at, finished_at FROM timers WHERE status <> 'finished'`).
			Scan(&t.ID, &key, &status, &started, &finished)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		t.CardKey = domain.CardKey(key)
		t.Status = domain.TimerStatus(status)
		t.StartedAt = fromUnix(started)
		if finished.Valid {
			t.FinishedAt = fromUnix(finished.Int64)
		}
		if t.Segments, err = loadSegments(ctx, tx, t.ID); err != nil {
			return err
		}
		active = &t
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("active timer: %w", err)
	}
	return active, nil
}

// CreateTimer inserts t and its segments in one transaction. On success it
// assigns t.ID and the segment IDs; on error t is left untouched.
func (s *Store) CreateTimer(ctx context.Context, t *domain.Timer) error {
	var timerID int64
	segmentIDs := make([]int64, len(t.Segments))
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO timers (card_key, status, started_at, finished_at) VALUES (?, ?, ?, ?)`,
			string(t.CardKey), string(t.Status), toUnix(t.StartedAt), nullUnix(t.FinishedAt))
		if err != nil {
			return err
		}
		if timerID, err = res.LastInsertId(); err != nil {
			return err
		}
		for i, seg := range t.Segments {
			if segmentIDs[i], err = addSegment(ctx, tx, timerID, seg); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("create timer %s: %w", t.CardKey, err)
	}

	t.ID = timerID
	for i := range t.Segments {
		t.Segments[i].ID = segmentIDs[i]
	}
	return nil
}

// SaveTimer atomically stores t's status and finished time, updates its
// existing segments and inserts the new ones (ID 0), assigning their IDs. On
// any error the transaction is rolled back and t is left untouched.
func (s *Store) SaveTimer(ctx context.Context, t *domain.Timer) error {
	newIDs := make(map[int]int64)
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE timers SET status = ?, finished_at = ? WHERE id = ?`,
			string(t.Status), nullUnix(t.FinishedAt), t.ID)
		if err != nil {
			return err
		}
		if err := expectOneRow(res, "timer", t.ID); err != nil {
			return err
		}
		// Existing segments first: closing the open segment must happen
		// before a new open one is inserted (one open segment per timer).
		for _, seg := range t.Segments {
			if seg.ID != 0 {
				if err := updateSegment(ctx, tx, t.ID, seg); err != nil {
					return err
				}
			}
		}
		for i, seg := range t.Segments {
			if seg.ID == 0 {
				if newIDs[i], err = addSegment(ctx, tx, t.ID, seg); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("save timer %d: %w", t.ID, err)
	}

	for i, id := range newIDs {
		t.Segments[i].ID = id
	}
	return nil
}

// SegmentsOverlapping returns the segments that intersect p, open ones
// included, ordered by start. Clipping to p is left to domain.Summarize.
func (s *Store) SegmentsOverlapping(ctx context.Context, p domain.Period) ([]domain.SegmentRef, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT tm.card_key, seg.started_at, seg.ended_at
		   FROM segments seg
		   JOIN timers tm ON tm.id = seg.timer_id
		  WHERE seg.started_at < ? AND (seg.ended_at IS NULL OR seg.ended_at > ?)
		  ORDER BY seg.started_at, seg.id`,
		toUnix(p.To), toUnix(p.From))
	if err != nil {
		return nil, fmt.Errorf("segments overlapping: %w", err)
	}
	defer rows.Close()

	refs := []domain.SegmentRef{}
	for rows.Next() {
		var (
			key     string
			started int64
			ended   sql.NullInt64
		)
		if err := rows.Scan(&key, &started, &ended); err != nil {
			return nil, fmt.Errorf("segments overlapping: %w", err)
		}
		ref := domain.SegmentRef{CardKey: domain.CardKey(key), StartedAt: fromUnix(started)}
		if ended.Valid {
			ref.EndedAt = fromUnix(ended.Int64)
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("segments overlapping: %w", err)
	}
	return refs, nil
}

// FinishedTimers returns at most limit finished timers whose segments add up
// to more than 0 s, ordered by finished_at, then id, both descending. Seconds
// is the sum of the segment durations. A limit below 1 returns none (SQLite
// reads a negative LIMIT as no limit at all).
func (s *Store) FinishedTimers(ctx context.Context, limit int) ([]domain.FinishedTimer, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT tm.id, tm.card_key, tm.finished_at, SUM(seg.duration_seconds) AS seconds
		   FROM timers tm
		   JOIN segments seg ON seg.timer_id = tm.id
		  WHERE tm.status = 'finished'
		  GROUP BY tm.id
		 HAVING seconds > 0
		  ORDER BY tm.finished_at DESC, tm.id DESC
		  LIMIT ?`,
		max(limit, 0))
	if err != nil {
		return nil, fmt.Errorf("finished timers: %w", err)
	}
	defer rows.Close()

	timers := []domain.FinishedTimer{}
	for rows.Next() {
		var (
			ft       domain.FinishedTimer
			key      string
			finished int64
		)
		if err := rows.Scan(&ft.TimerID, &key, &finished, &ft.Seconds); err != nil {
			return nil, fmt.Errorf("finished timers: %w", err)
		}
		ft.CardKey = domain.CardKey(key)
		ft.FinishedAt = fromUnix(finished)
		timers = append(timers, ft)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("finished timers: %w", err)
	}
	return timers, nil
}

// Heartbeat returns the last stored heartbeat; false if none was stored.
func (s *Store) Heartbeat(ctx context.Context) (time.Time, bool, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM app_state WHERE key = ?`, heartbeatKey).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("heartbeat: %w", err)
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("heartbeat: invalid value %q: %w", value, err)
	}
	return fromUnix(n), true, nil
}

// SetHeartbeat stores at as the last heartbeat, in Unix seconds.
func (s *Store) SetHeartbeat(ctx context.Context, at time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO app_state (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		heartbeatKey, strconv.FormatInt(toUnix(at), 10))
	if err != nil {
		return fmt.Errorf("set heartbeat: %w", err)
	}
	return nil
}

// inTx runs fn in a transaction, committing if it succeeds and rolling back
// otherwise. With a single connection, it also keeps other statements from
// interleaving with fn's.
func (s *Store) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func loadSegments(ctx context.Context, tx *sql.Tx, timerID int64) ([]domain.Segment, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, started_at, ended_at, end_reason FROM segments WHERE timer_id = ? ORDER BY started_at, id`,
		timerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var segments []domain.Segment
	for rows.Next() {
		var (
			seg     domain.Segment
			started int64
			ended   sql.NullInt64
			reason  sql.NullString
		)
		if err := rows.Scan(&seg.ID, &started, &ended, &reason); err != nil {
			return nil, err
		}
		seg.StartedAt = fromUnix(started)
		if ended.Valid {
			seg.EndedAt = fromUnix(ended.Int64)
			seg.EndReason = domain.EndReason(reason.String)
		}
		segments = append(segments, seg)
	}
	return segments, rows.Err()
}

// closedColumns returns ended_at, duration_seconds and end_reason, all NULL
// for an open segment. duration_seconds = ended_at − started_at (RN-06).
func closedColumns(seg domain.Segment) (ended, duration sql.NullInt64, reason sql.NullString) {
	if seg.IsOpen() {
		return ended, duration, reason
	}
	end := toUnix(seg.EndedAt)
	ended = sql.NullInt64{Int64: end, Valid: true}
	duration = sql.NullInt64{Int64: end - toUnix(seg.StartedAt), Valid: true}
	reason = sql.NullString{String: string(seg.EndReason), Valid: true}
	return ended, duration, reason
}

func addSegment(ctx context.Context, tx *sql.Tx, timerID int64, seg domain.Segment) (int64, error) {
	ended, duration, reason := closedColumns(seg)
	res, err := tx.ExecContext(ctx,
		`INSERT INTO segments (timer_id, started_at, ended_at, duration_seconds, end_reason) VALUES (?, ?, ?, ?, ?)`,
		timerID, toUnix(seg.StartedAt), ended, duration, reason)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func updateSegment(ctx context.Context, tx *sql.Tx, timerID int64, seg domain.Segment) error {
	ended, duration, reason := closedColumns(seg)
	res, err := tx.ExecContext(ctx,
		`UPDATE segments SET ended_at = ?, duration_seconds = ?, end_reason = ? WHERE id = ? AND timer_id = ?`,
		ended, duration, reason, seg.ID, timerID)
	if err != nil {
		return err
	}
	return expectOneRow(res, "segment", seg.ID)
}

func expectOneRow(res sql.Result, what string, id int64) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("%s %d: %w", what, id, ErrNotFound)
	}
	return nil
}
