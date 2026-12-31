package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Entry represents a saved zoxide-style command snip in the local DB.
type Entry struct {
	Alias       string    `json:"alias"`
	Command     string    `json:"command"`
	Description string    `json:"description,omitempty"`
	Category    string    `json:"category,omitempty"`
	UseCount    int       `json:"use_count"`
	LastUsed    time.Time `json:"last_used"`
	CreatedAt   time.Time `json:"created_at"`
}

// Store manages the persistent JSON database of snips.
type Store struct {
	path    string
	Entries map[string]*Entry `json:"entries"`
}

// Open loads (or initializes) the snip database in configDir.
func Open(configDir string) (*Store, error) {
	dbPath := filepath.Join(configDir, "snips.db.json")
	st := &Store{
		path:    dbPath,
		Entries: make(map[string]*Entry),
	}
	data, err := os.ReadFile(dbPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return st, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return st, nil
	}
	if err := json.Unmarshal(data, &st.Entries); err != nil {
		return nil, err
	}
	if st.Entries == nil {
		st.Entries = make(map[string]*Entry)
	}
	return st, nil
}

func (s *Store) persist() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.Entries, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

// Save creates or updates a command alias in the DB.
func (s *Store) Save(alias, command, description, category string) error {
	alias = strings.TrimSpace(alias)
	command = strings.TrimSpace(command)
	if alias == "" || command == "" {
		return errors.New("alias and command cannot be empty")
	}
	now := time.Now()
	if existing, ok := s.Entries[alias]; ok {
		existing.Command = command
		if description != "" {
			existing.Description = description
		}
		if category != "" {
			existing.Category = category
		}
	} else {
		s.Entries[alias] = &Entry{
			Alias:       alias,
			Command:     command,
			Description: description,
			Category:    category,
			CreatedAt:   now,
		}
	}
	return s.persist()
}

// Get returns an entry by exact or case-insensitive alias match.
func (s *Store) Get(alias string) (*Entry, bool) {
	if e, ok := s.Entries[alias]; ok {
		return e, true
	}
	lower := strings.ToLower(alias)
	for k, e := range s.Entries {
		if strings.ToLower(k) == lower {
			return e, true
		}
	}
	return nil, false
}

// RecordUse increments usage count and updates LastUsed timestamp.
func (s *Store) RecordUse(alias string) error {
	e, ok := s.Get(alias)
	if !ok {
		return errors.New("snip not found")
	}
	e.UseCount++
	e.LastUsed = time.Now()
	return s.persist()
}

// Remove deletes an alias from the DB.
func (s *Store) Remove(alias string) bool {
	if _, ok := s.Entries[alias]; ok {
		delete(s.Entries, alias)
		_ = s.persist()
		return true
	}
	return false
}

// List returns all entries sorted by frecency (UseCount desc, LastUsed desc, Alias asc).
func (s *Store) List() []*Entry {
	out := make([]*Entry, 0, len(s.Entries))
	for _, e := range s.Entries {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UseCount != out[j].UseCount {
			return out[i].UseCount > out[j].UseCount
		}
		if !out[i].LastUsed.Equal(out[j].LastUsed) {
			return out[i].LastUsed.After(out[j].LastUsed)
		}
		return strings.ToLower(out[i].Alias) < strings.ToLower(out[j].Alias)
	})
	return out
}

// Search filters entries by case-insensitive substring match on alias, command, or description.
func (s *Store) Search(query string) []*Entry {
	q := strings.ToLower(strings.TrimSpace(query))
	all := s.List()
	if q == "" {
		return all
	}
	var matched []*Entry
	for _, e := range all {
		if strings.Contains(strings.ToLower(e.Alias), q) ||
			strings.Contains(strings.ToLower(e.Command), q) ||
			strings.Contains(strings.ToLower(e.Description), q) {
			matched = append(matched, e)
		}
	}
	return matched
}

// Export writes all entries to a portable JSON file.
func (s *Store) Export(outPath string) error {
	data, err := json.MarshalIndent(s.Entries, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(outPath, data, 0644)
}

// Import merges entries from a JSON file into the DB.
func (s *Store) Import(inPath string) (int, error) {
	data, err := os.ReadFile(inPath)
	if err != nil {
		return 0, err
	}
	var incoming map[string]*Entry
	if err := json.Unmarshal(data, &incoming); err != nil {
		return 0, err
	}
	count := 0
	for k, e := range incoming {
		if e == nil || e.Command == "" {
			continue
		}
		if e.Alias == "" {
			e.Alias = k
		}
		s.Entries[e.Alias] = e
		count++
	}
	return count, s.persist()
}
