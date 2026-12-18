package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const referenceDate = "2026-12-18"

type Entry struct {
	Date        string `json:"date"`
	Title       string `json:"title"`
	Observation string `json:"observation"`
	Result      string `json:"result"`
	NextStep    string `json:"next_step"`
	Due         string `json:"due"`
}
type Item struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Detail   string  `json:"detail"`
	Score    float64 `json:"score"`
	Date     string  `json:"date"`
	Due      string  `json:"due"`
	Overdue  bool    `json:"overdue"`
}
type Summary struct {
	Total         int            `json:"total"`
	AverageScore  float64        `json:"average_score"`
	Top           string         `json:"top"`
	Categories    map[string]int `json:"categories"`
	Items         []Item         `json:"items"`
	OverdueCount  int            `json:"overdue_count"`
	CompleteCount int            `json:"complete_count"`
	ReferenceDate string         `json:"reference_date"`
}

func Analyze(raw []byte) (Summary, error) {
	var entries []Entry
	if err := json.Unmarshal(raw, &entries); err != nil {
		var wrap struct {
			Items []Entry `json:"items"`
		}
		if err2 := json.Unmarshal(raw, &wrap); err2 != nil || len(wrap.Items) == 0 {
			return Summary{}, fmt.Errorf("expected a non-empty JSON array of notebook entries")
		}
		entries = wrap.Items
	}
	if len(entries) == 0 {
		return Summary{}, fmt.Errorf("expected a non-empty JSON array of notebook entries")
	}
	ref, _ := time.Parse("2006-01-02", referenceDate)
	sum := Summary{Categories: map[string]int{}, ReferenceDate: referenceDate}
	total := 0.0
	for _, e := range entries {
		if strings.TrimSpace(e.Title) == "" {
			return Summary{}, fmt.Errorf("each entry needs a title")
		}
		if _, err := time.Parse("2006-01-02", e.Date); err != nil {
			return Summary{}, fmt.Errorf("entry %q needs a YYYY-MM-DD date", e.Title)
		}
		fields := []string{e.Date, e.Title, e.Observation, e.Result, e.NextStep, e.Due}
		present := 0
		for _, f := range fields {
			if strings.TrimSpace(f) != "" {
				present++
			}
		}
		score := math.Round(float64(present) / 6 * 100)
		overdue := false
		if due, err := time.Parse("2006-01-02", e.Due); err == nil && due.Before(ref) && strings.TrimSpace(e.NextStep) != "" {
			overdue = true
		}
		status := "Incomplete"
		switch {
		case overdue:
			status = "Overdue next step"
		case present == 6:
			status = "Complete"
		case strings.TrimSpace(e.NextStep) == "":
			status = "Needs next step"
		}
		if overdue {
			sum.OverdueCount++
		}
		if present == 6 {
			sum.CompleteCount++
		}
		sum.Categories[status]++
		total += score
		sum.Items = append(sum.Items, Item{
			Name: e.Title, Category: status, Score: score, Date: e.Date, Due: e.Due, Overdue: overdue,
			Detail: fmt.Sprintf("%s · %s → %s · next: %s (due %s)", e.Date, e.Observation, e.Result, e.NextStep, e.Due),
		})
	}
	sort.SliceStable(sum.Items, func(i, j int) bool { return sum.Items[i].Date < sum.Items[j].Date })
	sum.Total = len(sum.Items)
	sum.AverageScore = math.Round(total/float64(sum.Total)*10) / 10
	best := -1.0
	for _, it := range sum.Items {
		if it.Score > best {
			best, sum.Top = it.Score, it.Name
		}
	}
	return sum, nil
}

func Demo() Summary {
	s, err := Analyze([]byte(demoJSON))
	if err != nil {
		panic(err)
	}
	return s
}

const demoJSON = `[{"date": "2026-12-10", "title": "Buffer titration", "observation": "pH drifted after 20 min", "result": "7.42 ± 0.03", "next_step": "Repeat with fresh buffer", "due": "2026-12-16"}, {"date": "2026-12-12", "title": "Crystal growth", "observation": "Needles formed at 4 °C", "result": "Yield 61%", "next_step": "Photograph and weigh", "due": "2026-12-20"}, {"date": "2026-12-14", "title": "Sensor calibration", "observation": "Offset stable across runs", "result": "+0.8 units", "next_step": "", "due": "2026-12-15"}, {"date": "2026-12-15", "title": "Culture check", "observation": "No contamination seen", "result": "OD600 0.84", "next_step": "Freeze aliquots", "due": "2026-12-19"}]`
