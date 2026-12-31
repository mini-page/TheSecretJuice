package telemetry

import (
	"database/sql"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	_ "modernc.org/sqlite"
)

// RunRecord stores one module or command invocation (never stores secrets).
type RunRecord struct {
	ID         int64     `json:"id"`
	Module     string    `json:"module"`
	Command    string    `json:"command"`
	DurationMs float64   `json:"duration_ms"`
	ExitCode   int       `json:"exit_code"`
	InvokedVia string    `json:"invoked_via"` // juice | standalone | dashboard
	StartedAt  time.Time `json:"started_at"`
}

// BootSample captures shell or loader startup time.
type BootSample struct {
	ID            int64     `json:"id"`
	Shell         string    `json:"shell"`
	TotalMs       float64   `json:"total_ms"`
	BreakdownJSON string    `json:"breakdown_json"`
	RecordedAt    time.Time `json:"recorded_at"`
}

// HealthRecord stores a module health probe result.
type HealthRecord struct {
	Module    string    `json:"module"`
	Status    string    `json:"status"` // healthy | pending | broken | disabled
	Message   string    `json:"message"`
	CheckedAt time.Time `json:"checked_at"`
}

// ScanRecord logs a PDFy document threat analysis summary.
type ScanRecord struct {
	ID           int64     `json:"id"`
	FileName     string    `json:"file_name"`
	FileType     string    `json:"file_type"`
	SHA256       string    `json:"sha256"`
	Score        int       `json:"score"`
	Verdict      string    `json:"verdict"`
	DurationMs   float64   `json:"duration_ms"`
	FindingCount int       `json:"finding_count"`
	ScannedAt    time.Time `json:"scanned_at"`
}

// ModuleStat aggregates timing and reliability metrics per module.
type ModuleStat struct {
	Module   string
	Runs     int
	Errors   int
	AvgMs    float64
	MinMs    float64
	MaxMs    float64
	P50Ms    float64
	P95Ms    float64
	LastRun  time.Time
	Samples  []float64
}

// DailyBucket holds invocation counts for a single calendar day.
type DailyBucket struct {
	Day   string
	Label string
	Count int
}

// Store wraps ~/.juice/juice.db (WAL pure-Go SQLite).
type Store struct {
	db *sql.DB
}

// DBPath returns ~/.juice/juice.db.
func DBPath() string {
	return filepath.Join(manifest.ResolveDataDir(), "juice.db")
}

// Open opens (and initializes schema for) the telemetry SQLite database.
func Open() (*Store, error) {
	return OpenAt(DBPath())
}

// OpenAt opens a telemetry database at an explicit path (useful for tests).
func OpenAt(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA journal_mode=WAL; PRAGMA busy_timeout=3000;`); err != nil {
		_ = db.Close()
		return nil, err
	}
	schema := `
	CREATE TABLE IF NOT EXISTS runs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		module TEXT NOT NULL,
		command TEXT NOT NULL,
		duration_ms REAL NOT NULL,
		exit_code INTEGER NOT NULL,
		invoked_via TEXT NOT NULL,
		started_at INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_runs_module_time ON runs(module, started_at DESC);
	CREATE INDEX IF NOT EXISTS idx_runs_time ON runs(started_at DESC);

	CREATE TABLE IF NOT EXISTS boot_samples (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		shell TEXT NOT NULL,
		total_ms REAL NOT NULL,
		breakdown_json TEXT NOT NULL,
		recorded_at INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS health_checks (
		module TEXT PRIMARY KEY,
		status TEXT NOT NULL,
		message TEXT NOT NULL,
		checked_at INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS pdfy_scans (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		file_name TEXT NOT NULL,
		file_type TEXT NOT NULL,
		sha256 TEXT NOT NULL,
		score INTEGER NOT NULL,
		verdict TEXT NOT NULL,
		duration_ms REAL NOT NULL,
		finding_count INTEGER NOT NULL,
		scanned_at INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_scans_time ON pdfy_scans(scanned_at DESC);
	`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close closes the underlying SQLite connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// RecordRun appends a command execution telemetry record.
func (s *Store) RecordRun(r RunRecord) error {
	if r.StartedAt.IsZero() {
		r.StartedAt = time.Now()
	}
	if r.InvokedVia == "" {
		r.InvokedVia = "standalone"
	}
	_, err := s.db.Exec(
		`INSERT INTO runs (module, command, duration_ms, exit_code, invoked_via, started_at) VALUES (?, ?, ?, ?, ?, ?)`,
		r.Module, r.Command, r.DurationMs, r.ExitCode, r.InvokedVia, r.StartedAt.Unix(),
	)
	return err
}

// RecordBoot saves a shell startup timing sample.
func (s *Store) RecordBoot(b BootSample) error {
	if b.RecordedAt.IsZero() {
		b.RecordedAt = time.Now()
	}
	if b.BreakdownJSON == "" {
		b.BreakdownJSON = "{}"
	}
	_, err := s.db.Exec(
		`INSERT INTO boot_samples (shell, total_ms, breakdown_json, recorded_at) VALUES (?, ?, ?, ?)`,
		b.Shell, b.TotalMs, b.BreakdownJSON, b.RecordedAt.Unix(),
	)
	return err
}

// RecordHealth upserts the latest health status for a module.
func (s *Store) RecordHealth(h HealthRecord) error {
	if h.CheckedAt.IsZero() {
		h.CheckedAt = time.Now()
	}
	_, err := s.db.Exec(
		`INSERT INTO health_checks (module, status, message, checked_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(module) DO UPDATE SET status=excluded.status, message=excluded.message, checked_at=excluded.checked_at`,
		h.Module, h.Status, h.Message, h.CheckedAt.Unix(),
	)
	return err
}

// RecordScan stores a PDFy scan summary row.
func (s *Store) RecordScan(sc ScanRecord) error {
	if sc.ScannedAt.IsZero() {
		sc.ScannedAt = time.Now()
	}
	_, err := s.db.Exec(
		`INSERT INTO pdfy_scans (file_name, file_type, sha256, score, verdict, duration_ms, finding_count, scanned_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		sc.FileName, sc.FileType, sc.SHA256, sc.Score, sc.Verdict, sc.DurationMs, sc.FindingCount, sc.ScannedAt.Unix(),
	)
	return err
}

// RecentRuns returns the newest execution records, optionally filtered by module.
func (s *Store) RecentRuns(limit int, module string) ([]RunRecord, error) {
	if limit <= 0 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	if module != "" {
		rows, err = s.db.Query(
			`SELECT id, module, command, duration_ms, exit_code, invoked_via, started_at FROM runs WHERE module = ? ORDER BY started_at DESC, id DESC LIMIT ?`,
			module, limit,
		)
	} else {
		rows, err = s.db.Query(
			`SELECT id, module, command, duration_ms, exit_code, invoked_via, started_at FROM runs ORDER BY started_at DESC, id DESC LIMIT ?`,
			limit,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RunRecord
	for rows.Next() {
		var r RunRecord
		var ts int64
		if err := rows.Scan(&r.ID, &r.Module, &r.Command, &r.DurationMs, &r.ExitCode, &r.InvokedVia, &ts); err != nil {
			return nil, err
		}
		r.StartedAt = time.Unix(ts, 0)
		out = append(out, r)
	}
	return out, rows.Err()
}

// ModuleStats computes latency percentiles and error rates over the last N days.
func (s *Store) ModuleStats(days int) (map[string]ModuleStat, []float64, error) {
	if days <= 0 {
		days = 30
	}
	since := time.Now().AddDate(0, 0, -days).Unix()
	rows, err := s.db.Query(
		`SELECT module, duration_ms, exit_code, started_at FROM runs WHERE started_at >= ? ORDER BY started_at ASC`,
		since,
	)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	stats := map[string]ModuleStat{}
	var allSamples []float64
	for rows.Next() {
		var mod string
		var dur float64
		var code int
		var ts int64
		if err := rows.Scan(&mod, &dur, &code, &ts); err != nil {
			return nil, nil, err
		}
		st := stats[mod]
		st.Module = mod
		st.Runs++
		if code != 0 {
			st.Errors++
		}
		t := time.Unix(ts, 0)
		if t.After(st.LastRun) {
			st.LastRun = t
		}
		st.Samples = append(st.Samples, dur)
		stats[mod] = st
		allSamples = append(allSamples, dur)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	for mod, st := range stats {
		if len(st.Samples) == 0 {
			continue
		}
		sorted := make([]float64, len(st.Samples))
		copy(sorted, st.Samples)
		sort.Float64s(sorted)
		sum := 0.0
		for _, v := range sorted {
			sum += v
		}
		st.AvgMs = sum / float64(len(sorted))
		st.MinMs = sorted[0]
		st.MaxMs = sorted[len(sorted)-1]
		st.P50Ms = percentile(sorted, 0.50)
		st.P95Ms = percentile(sorted, 0.95)
		stats[mod] = st
	}
	return stats, allSamples, nil
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// DailyActivity returns run counts per day for the last N days.
func (s *Store) DailyActivity(days int) ([]DailyBucket, error) {
	if days <= 0 {
		days = 14
	}
	now := time.Now()
	buckets := make([]DailyBucket, days)
	indexByDay := map[string]int{}
	for i := 0; i < days; i++ {
		d := now.AddDate(0, 0, -(days - 1 - i))
		key := d.Format("2006-01-02")
		buckets[i] = DailyBucket{Day: key, Label: d.Format("02")}
		indexByDay[key] = i
	}
	since := now.AddDate(0, 0, -(days - 1)).Truncate(24 * time.Hour).Unix()
	rows, err := s.db.Query(`SELECT started_at FROM runs WHERE started_at >= ?`, since)
	if err != nil {
		return buckets, err
	}
	defer rows.Close()
	for rows.Next() {
		var ts int64
		if err := rows.Scan(&ts); err != nil {
			continue
		}
		key := time.Unix(ts, 0).Format("2006-01-02")
		if idx, ok := indexByDay[key]; ok {
			buckets[idx].Count++
		}
	}
	return buckets, rows.Err()
}

// RecentBoots returns recent boot samples newest first.
func (s *Store) RecentBoots(limit int) ([]BootSample, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(
		`SELECT id, shell, total_ms, breakdown_json, recorded_at FROM boot_samples ORDER BY recorded_at DESC, id DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BootSample
	for rows.Next() {
		var b BootSample
		var ts int64
		if err := rows.Scan(&b.ID, &b.Shell, &b.TotalMs, &b.BreakdownJSON, &ts); err != nil {
			return nil, err
		}
		b.RecordedAt = time.Unix(ts, 0)
		out = append(out, b)
	}
	return out, rows.Err()
}

// LatestHealth returns all cached health checks keyed by module.
func (s *Store) LatestHealth() (map[string]HealthRecord, error) {
	rows, err := s.db.Query(`SELECT module, status, message, checked_at FROM health_checks`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]HealthRecord{}
	for rows.Next() {
		var h HealthRecord
		var ts int64
		if err := rows.Scan(&h.Module, &h.Status, &h.Message, &ts); err != nil {
			return nil, err
		}
		h.CheckedAt = time.Unix(ts, 0)
		out[h.Module] = h
	}
	return out, rows.Err()
}

// RecentScans returns recent PDFy scan history records.
func (s *Store) RecentScans(limit int) ([]ScanRecord, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := s.db.Query(
		`SELECT id, file_name, file_type, sha256, score, verdict, duration_ms, finding_count, scanned_at FROM pdfy_scans ORDER BY scanned_at DESC, id DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ScanRecord
	for rows.Next() {
		var sc ScanRecord
		var ts int64
		if err := rows.Scan(&sc.ID, &sc.FileName, &sc.FileType, &sc.SHA256, &sc.Score, &sc.Verdict, &sc.DurationMs, &sc.FindingCount, &ts); err != nil {
			return nil, err
		}
		sc.ScannedAt = time.Unix(ts, 0)
		out = append(out, sc)
	}
	return out, rows.Err()
}

// RecordRunBestEffort opens DB, logs one run, and ignores errors (never blocks tools).
func RecordRunBestEffort(module, command string, durationMs float64, exitCode int, via string) {
	s, err := Open()
	if err != nil {
		return
	}
	defer s.Close()
	_ = s.RecordRun(RunRecord{
		Module:     module,
		Command:    command,
		DurationMs: durationMs,
		ExitCode:   exitCode,
		InvokedVia: via,
		StartedAt:  time.Now(),
	})
}
