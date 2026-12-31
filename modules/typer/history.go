package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Session struct {
	WPM         float64        `json:"wpm"`
	RawWPM      float64        `json:"raw_wpm"`
	Accuracy    float64        `json:"accuracy"`
	Errors      int            `json:"errors"`
	Characters  int            `json:"characters"`
	Duration    int            `json:"duration"` // in seconds
	Date        time.Time      `json:"date"`
	Content     string         `json:"content"`
	Difficulty  string         `json:"difficulty"`
	Backspaces  int            `json:"backspaces"`
	TroubleKeys map[string]int `json:"trouble_keys"`
}

type History struct {
	Sessions []Session `json:"sessions"`
}

func getHistoryFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".config", "typer")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "history.json"), nil
}

func LoadHistory() (*History, error) {
	path, err := getHistoryFilePath()
	if err != nil {
		return &History{}, err
	}

	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return &History{Sessions: []Session{}}, nil
	}

	data, err := ioutil.ReadFile(path)
	if err != nil {
		return &History{}, err
	}

	var h History
	if err := json.Unmarshal(data, &h); err != nil {
		return &History{Sessions: []Session{}}, nil
	}

	return &h, nil
}

func SaveSession(s Session) error {
	h, err := LoadHistory()
	if err != nil {
		h = &History{Sessions: []Session{}}
	}

	h.Sessions = append(h.Sessions, s)

	path, err := getHistoryFilePath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(path, data, 0644)
}

type StatsSummary struct {
	TotalTests    int
	BestWPM       float64
	AverageWPM    float64
	BestAccuracy  float64
	TotalWords    int
	TotalTimeSec  int
	TroubleKeys   []TroubleKey
}

type TroubleKey struct {
	Key   string
	Count int
}

func GetStatsForPeriod(h *History, period string) StatsSummary {
	var filtered []Session
	now := time.Now()

	for _, s := range h.Sessions {
		include := false
		switch period {
		case "Today":
			include = s.Date.Year() == now.Year() && s.Date.YearDay() == now.YearDay()
		case "Week":
			year, week := s.Date.ISOWeek()
			currYear, currWeek := now.ISOWeek()
			include = year == currYear && week == currWeek
		case "Month":
			include = s.Date.Year() == now.Year() && s.Date.Month() == now.Month()
		case "All Time":
			include = true
		default:
			include = true
		}
		if include {
			filtered = append(filtered, s)
		}
	}

	if len(filtered) == 0 {
		return StatsSummary{}
	}

	totalWPM := 0.0
	bestWPM := 0.0
	bestAcc := 0.0
	totalWords := 0
	totalTimeSec := 0
	troubles := make(map[string]int)

	for _, s := range filtered {
		totalWPM += s.WPM
		if s.WPM > bestWPM {
			bestWPM = s.WPM
		}
		if s.Accuracy > bestAcc {
			bestAcc = s.Accuracy
		}
		totalWords += s.Characters / 5
		totalTimeSec += s.Duration
		for k, v := range s.TroubleKeys {
			troubles[k] += v
		}
	}

	var troubleList []TroubleKey
	for k, v := range troubles {
		troubleList = append(troubleList, TroubleKey{Key: k, Count: v})
	}
	sort.Slice(troubleList, func(i, j int) bool {
		return troubleList[i].Count > troubleList[j].Count
	})

	return StatsSummary{
		TotalTests:   len(filtered),
		BestWPM:      bestWPM,
		AverageWPM:   totalWPM / float64(len(filtered)),
		BestAccuracy: bestAcc,
		TotalWords:   totalWords,
		TotalTimeSec: totalTimeSec,
		TroubleKeys:  troubleList,
	}
}

func ExportCSV(h *History, targetPath string) error {
	content := "Date,WPM,RawWPM,Accuracy,Errors,Characters,Duration,Content,Difficulty,Backspaces\n"
	for _, s := range h.Sessions {
		content += fmt.Sprintf("%s,%.2f,%.2f,%.2f,%d,%d,%d,%s,%s,%d\n",
			s.Date.Format(time.RFC3339),
			s.WPM,
			s.RawWPM,
			s.Accuracy,
			s.Errors,
			s.Characters,
			s.Duration,
			s.Content,
			s.Difficulty,
			s.Backspaces,
		)
	}
	return ioutil.WriteFile(targetPath, []byte(content), 0644)
}

type ConfigSettings struct {
	Theme       string `json:"theme"`
	Sounds      bool   `json:"sounds"`
	CursorStyle string `json:"cursor_style"`
	LiveWPM     bool   `json:"live_wpm"`
	FontSize    string `json:"font_size"`
}

func DefaultSettings() ConfigSettings {
	return ConfigSettings{
		Theme:       "Catppuccin",
		Sounds:      false,
		CursorStyle: "Block",
		LiveWPM:     true,
		FontSize:    "Normal",
	}
}

func getSettingsFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".config", "typer")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

func LoadSettings() ConfigSettings {
	path, err := getSettingsFilePath()
	if err != nil {
		return DefaultSettings()
	}

	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return DefaultSettings()
	}

	data, err := ioutil.ReadFile(path)
	if err != nil {
		return DefaultSettings()
	}

	var s ConfigSettings
	if err := json.Unmarshal(data, &s); err != nil {
		return DefaultSettings()
	}

	return s
}

func SaveSettings(s ConfigSettings) error {
	path, err := getSettingsFilePath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(path, data, 0644)
}

