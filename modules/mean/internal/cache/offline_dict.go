package cache

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mini-page/TheSecretJuice/modules/mean/internal/models"
)

// EnsureOfflineTable initializes the optional bulk public-domain dictionary table.
func (db *DB) EnsureOfflineTable() error {
	_, err := db.db.Exec(`
		CREATE TABLE IF NOT EXISTS offline_words (
			word       TEXT PRIMARY KEY,
			definition TEXT NOT NULL,
			source     TEXT NOT NULL DEFAULT 'websters-1913'
		);
	`)
	return err
}

// GetOfflineWord retrieves a definition from the bulk offline SQLite dictionary table.
func (db *DB) GetOfflineWord(word string) (*models.Word, error) {
	if err := db.EnsureOfflineTable(); err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(word))
	row := db.db.QueryRow(`SELECT word, definition, source FROM offline_words WHERE word = ?`, q)
	var wName, def, src string
	if err := row.Scan(&wName, &def, &src); err != nil {
		return nil, nil
	}
	return &models.Word{
		Word:        wName,
		Definitions: []models.Definition{{PartOfSpeech: "entry", Meaning: def}},
		Source:      src,
		CachedAt:    time.Now(),
	}, nil
}

// OfflineCount returns how many entries live in the offline dictionary table and cache.
func (db *DB) OfflineCount() (cached int, offline int) {
	_ = db.EnsureOfflineTable()
	_ = db.db.QueryRow(`SELECT COUNT(*) FROM words`).Scan(&cached)
	_ = db.db.QueryRow(`SELECT COUNT(*) FROM offline_words`).Scan(&offline)
	return
}

// BrowseWords returns sorted words matching an optional prefix/substring across cache + offline_words.
func (db *DB) BrowseWords(query string, sourceFilter string, limit int) ([]string, error) {
	if err := db.EnsureOfflineTable(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 200
	}
	q := strings.ToLower(strings.TrimSpace(query))
	like := "%" + q + "%"

	var sqlStr string
	var args []any
	switch strings.ToLower(sourceFilter) {
	case "cached":
		if q == "" {
			sqlStr = `SELECT word FROM words ORDER BY word ASC LIMIT ?`
			args = []any{limit}
		} else {
			sqlStr = `SELECT word FROM words WHERE word LIKE ? ORDER BY word ASC LIMIT ?`
			args = []any{like, limit}
		}
	case "offline":
		if q == "" {
			sqlStr = `SELECT word FROM offline_words ORDER BY word ASC LIMIT ?`
			args = []any{limit}
		} else {
			sqlStr = `SELECT word FROM offline_words WHERE word LIKE ? ORDER BY word ASC LIMIT ?`
			args = []any{like, limit}
		}
	case "starred":
		if q == "" {
			sqlStr = `SELECT word FROM favorites ORDER BY word ASC LIMIT ?`
			args = []any{limit}
		} else {
			sqlStr = `SELECT word FROM favorites WHERE word LIKE ? ORDER BY word ASC LIMIT ?`
			args = []any{like, limit}
		}
	case "history":
		if q == "" {
			sqlStr = `SELECT DISTINCT word FROM history ORDER BY word ASC LIMIT ?`
			args = []any{limit}
		} else {
			sqlStr = `SELECT DISTINCT word FROM history WHERE word LIKE ? ORDER BY word ASC LIMIT ?`
			args = []any{like, limit}
		}
	default:
		if q == "" {
			sqlStr = `SELECT word FROM words UNION SELECT word FROM offline_words ORDER BY word ASC LIMIT ?`
			args = []any{limit}
		} else {
			sqlStr = `SELECT word FROM words WHERE word LIKE ? UNION SELECT word FROM offline_words WHERE word LIKE ? ORDER BY word ASC LIMIT ?`
			args = []any{like, like, limit}
		}
	}

	rows, err := db.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var w string
		if err := rows.Scan(&w); err == nil {
			out = append(out, w)
		}
	}
	return out, rows.Err()
}

// ImportOfflineJSONMap imports a {"word": "definition"} JSON dictionary (e.g. Webster's 1913) into SQLite.
func (db *DB) ImportOfflineJSONMap(r io.Reader, source string) (int, error) {
	if err := db.EnsureOfflineTable(); err != nil {
		return 0, err
	}
	var dict map[string]string
	if err := json.NewDecoder(r).Decode(&dict); err != nil {
		return 0, fmt.Errorf("invalid dictionary JSON (expected {\"word\": \"definition\"}): %w", err)
	}
	tx, err := db.db.Begin()
	if err != nil {
		return 0, err
	}
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO offline_words (word, definition, source) VALUES (?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return 0, err
	}
	defer stmt.Close()

	count := 0
	for k, v := range dict {
		word := strings.ToLower(strings.TrimSpace(k))
		def := strings.TrimSpace(v)
		if word == "" || def == "" {
			continue
		}
		if _, err := stmt.Exec(word, def, source); err != nil {
			_ = tx.Rollback()
			return 0, err
		}
		count++
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return count, nil
}

// ImportOfflineFile imports a local JSON dictionary file into SQLite.
func (db *DB) ImportOfflineFile(path, source string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return db.ImportOfflineJSONMap(f, source)
}

// DownloadOfflineWebsters downloads the open-source public-domain Webster's 1913 dictionary JSON.
func (db *DB) DownloadOfflineWebsters() (int, error) {
	const webstersURL = "https://raw.githubusercontent.com/matthewreagan/WebstersEnglishDictionary/master/dictionary.json"
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get(webstersURL)
	if err != nil {
		return 0, fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("download returned HTTP %d", resp.StatusCode)
	}
	return db.ImportOfflineJSONMap(resp.Body, "websters-1913")
}
