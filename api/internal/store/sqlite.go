package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	_ "modernc.org/sqlite"
)

// MediaItem represents a persisted media record in SQLite.
type MediaItem struct {
	ID          string    `json:"id"`
	SourceType  string    `json:"source_type"`
	Source      string    `json:"source"`
	Title       string    `json:"title"`
	Platform    string    `json:"platform,omitempty"`
	Preset      string    `json:"preset,omitempty"`
	Status      string    `json:"status"`
	Progress    float64   `json:"progress"`
	FilePath    string    `json:"file_path,omitempty"`
	Filename    string    `json:"filename,omitempty"`
	DurationSec float64   `json:"duration_sec,omitempty"`
	Language    string    `json:"language,omitempty"`
	SummaryJSON string    `json:"summary_json,omitempty"`
	Error       string    `json:"error,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Segment represents a timestamped transcript segment.
type Segment struct {
	ID       int64   `json:"id,omitempty"`
	MediaID  string  `json:"media_id,omitempty"`
	StartSec float64 `json:"start_sec"`
	EndSec   float64 `json:"end_sec"`
	Text     string  `json:"text"`
}

// SearchHit represents an FTS5 match across transcript segments.
type SearchHit struct {
	MediaID    string  `json:"media_id"`
	MediaTitle string  `json:"media_title"`
	SegmentID  int64   `json:"segment_id"`
	StartSec   float64 `json:"start_sec"`
	EndSec     float64 `json:"end_sec"`
	Text       string  `json:"text"`
}

// Store wraps SQLite persistence and FTS5 full-text search.
type Store struct {
	db *sql.DB
}

// Open initializes a SQLite database at dbPath and runs schema migrations.
func Open(dbPath string) (*Store, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("sqlite pragma %q: %w", p, err)
		}
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Ping verifies database connectivity.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS media_items (
	id TEXT PRIMARY KEY,
	source_type TEXT NOT NULL,
	source TEXT NOT NULL,
	title TEXT NOT NULL,
	platform TEXT NOT NULL DEFAULT '',
	preset TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	progress REAL NOT NULL DEFAULT 0,
	file_path TEXT NOT NULL DEFAULT '',
	filename TEXT NOT NULL DEFAULT '',
	duration_sec REAL NOT NULL DEFAULT 0,
	language TEXT NOT NULL DEFAULT '',
	summary_json TEXT NOT NULL DEFAULT '',
	error TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL,
	updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS transcript_segments (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	media_id TEXT NOT NULL REFERENCES media_items(id) ON DELETE CASCADE,
	start_sec REAL NOT NULL,
	end_sec REAL NOT NULL,
	text TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_segments_media_id ON transcript_segments(media_id, start_sec);

CREATE VIRTUAL TABLE IF NOT EXISTS transcript_fts USING fts5(
	media_id UNINDEXED,
	segment_id UNINDEXED,
	text
);
`
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("migrate sqlite schema: %w", err)
	}
	_, _ = s.db.Exec(`ALTER TABLE media_items ADD COLUMN summary_json TEXT NOT NULL DEFAULT '';`)
	return nil
}

// UpsertMedia inserts or updates a media item.
func (s *Store) UpsertMedia(ctx context.Context, item MediaItem) error {
	now := time.Now().UTC()
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = now
	}

	const q = `
INSERT INTO media_items (
	id, source_type, source, title, platform, preset, status, progress,
	file_path, filename, duration_sec, language, summary_json, error, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
	title = excluded.title,
	status = excluded.status,
	progress = excluded.progress,
	file_path = excluded.file_path,
	filename = excluded.filename,
	duration_sec = excluded.duration_sec,
	language = excluded.language,
	summary_json = excluded.summary_json,
	error = excluded.error,
	updated_at = excluded.updated_at;
`
	_, err := s.db.ExecContext(ctx, q,
		item.ID, item.SourceType, item.Source, item.Title, item.Platform, item.Preset,
		item.Status, item.Progress, item.FilePath, item.Filename, item.DurationSec,
		item.Language, item.SummaryJSON, item.Error, item.CreatedAt.UTC(), item.UpdatedAt.UTC(),
	)
	return err
}

// GetMedia retrieves a media item by ID.
func (s *Store) GetMedia(ctx context.Context, id string) (MediaItem, bool, error) {
	const q = `
SELECT id, source_type, source, title, platform, preset, status, progress,
       file_path, filename, duration_sec, language, summary_json, error, created_at, updated_at
FROM media_items WHERE id = ?;
`
	var item MediaItem
	err := s.db.QueryRowContext(ctx, q, id).Scan(
		&item.ID, &item.SourceType, &item.Source, &item.Title, &item.Platform,
		&item.Preset, &item.Status, &item.Progress, &item.FilePath, &item.Filename,
		&item.DurationSec, &item.Language, &item.SummaryJSON, &item.Error, &item.CreatedAt, &item.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return MediaItem{}, false, nil
	}
	if err != nil {
		return MediaItem{}, false, err
	}
	return item, true, nil
}

// DeleteMedia removes a media item and its FTS5/segment entries.
func (s *Store) DeleteMedia(ctx context.Context, id string) error {
	_, _ = s.db.ExecContext(ctx, `DELETE FROM transcript_fts WHERE media_id = ?;`, id)
	_, err := s.db.ExecContext(ctx, `DELETE FROM media_items WHERE id = ?;`, id)
	return err
}

// ListMedia lists media items, optionally filtered by status.
func (s *Store) ListMedia(ctx context.Context, status string, limit int) ([]MediaItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var rows *sql.Rows
	var err error
	if strings.TrimSpace(status) != "" {
		rows, err = s.db.QueryContext(ctx, `
SELECT id, source_type, source, title, platform, preset, status, progress,
       file_path, filename, duration_sec, language, summary_json, error, created_at, updated_at
FROM media_items WHERE status = ? ORDER BY created_at DESC LIMIT ?;
`, status, limit)
	} else {
		rows, err = s.db.QueryContext(ctx, `
SELECT id, source_type, source, title, platform, preset, status, progress,
       file_path, filename, duration_sec, language, summary_json, error, created_at, updated_at
FROM media_items ORDER BY created_at DESC LIMIT ?;
`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]MediaItem, 0)
	for rows.Next() {
		var item MediaItem
		if err := rows.Scan(
			&item.ID, &item.SourceType, &item.Source, &item.Title, &item.Platform,
			&item.Preset, &item.Status, &item.Progress, &item.FilePath, &item.Filename,
			&item.DurationSec, &item.Language, &item.SummaryJSON, &item.Error, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// SaveSegments replaces all transcript segments for mediaID and indexes them in FTS5.
func (s *Store) SaveSegments(ctx context.Context, mediaID string, segments []Segment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM transcript_fts WHERE media_id = ?;`, mediaID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM transcript_segments WHERE media_id = ?;`, mediaID); err != nil {
		return err
	}

	insertSeg, err := tx.PrepareContext(ctx, `INSERT INTO transcript_segments (media_id, start_sec, end_sec, text) VALUES (?, ?, ?, ?);`)
	if err != nil {
		return err
	}
	defer insertSeg.Close()

	insertFTS, err := tx.PrepareContext(ctx, `INSERT INTO transcript_fts (media_id, segment_id, text) VALUES (?, ?, ?);`)
	if err != nil {
		return err
	}
	defer insertFTS.Close()

	for _, seg := range segments {
		res, err := insertSeg.ExecContext(ctx, mediaID, seg.StartSec, seg.EndSec, seg.Text)
		if err != nil {
			return err
		}
		segID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := insertFTS.ExecContext(ctx, mediaID, segID, seg.Text); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetSegments returns ordered transcript segments for a media item.
func (s *Store) GetSegments(ctx context.Context, mediaID string) ([]Segment, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, media_id, start_sec, end_sec, text
FROM transcript_segments WHERE media_id = ? ORDER BY start_sec ASC;
`, mediaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	segments := make([]Segment, 0)
	for rows.Next() {
		var seg Segment
		if err := rows.Scan(&seg.ID, &seg.MediaID, &seg.StartSec, &seg.EndSec, &seg.Text); err != nil {
			return nil, err
		}
		segments = append(segments, seg)
	}
	return segments, rows.Err()
}

// Search performs full-text search across transcript segments using FTS5.
func (s *Store) Search(ctx context.Context, query string, mediaID string, limit int) ([]SearchHit, error) {
	cleanQuery := sanitizeFTS5Query(query)
	if cleanQuery == "" {
		return []SearchHit{}, nil
	}
	if limit <= 0 || limit > 100 {
		limit = 25
	}

	const baseSQL = `
SELECT ts.media_id, m.title, ts.id, ts.start_sec, ts.end_sec, ts.text
FROM transcript_fts f
JOIN transcript_segments ts ON ts.id = f.segment_id
JOIN media_items m ON m.id = ts.media_id
WHERE transcript_fts MATCH ?`

	var rows *sql.Rows
	var err error
	if strings.TrimSpace(mediaID) != "" {
		rows, err = s.db.QueryContext(ctx, baseSQL+" AND ts.media_id = ? ORDER BY rank LIMIT ?;", cleanQuery, mediaID, limit)
	} else {
		rows, err = s.db.QueryContext(ctx, baseSQL+" ORDER BY rank LIMIT ?;", cleanQuery, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hits := make([]SearchHit, 0)
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.MediaID, &h.MediaTitle, &h.SegmentID, &h.StartSec, &h.EndSec, &h.Text); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	return hits, rows.Err()
}

// FailStaleTranscriptions marks any media records left in "transcribing" from a previous
// server run as "error" so they do not stay stuck indefinitely after a restart.
func (s *Store) FailStaleTranscriptions(ctx context.Context) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
UPDATE media_items
SET status = 'error',
    error = 'transcripción interrumpida por reinicio del servidor',
    updated_at = CURRENT_TIMESTAMP
WHERE status = 'transcribing';`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// sanitizeFTS5Query wraps each non-empty search token in double quotes after stripping
// embedded quotes so FTS5 operators (-, :, *, OR, parentheses) cannot trigger syntax errors.
func sanitizeFTS5Query(raw string) string {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return ""
	}
	tokens := make([]string, 0, len(fields))
	for _, field := range fields {
		cleaned := strings.ReplaceAll(field, `"`, "")
		hasWordChar := false
		for _, r := range cleaned {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				hasWordChar = true
				break
			}
		}
		if !hasWordChar {
			continue
		}
		tokens = append(tokens, `"`+cleaned+`"`)
	}
	return strings.Join(tokens, " ")
}
