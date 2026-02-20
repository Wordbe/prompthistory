// Package core provides statistics calculation for prompthistory sessions.
package core

import (
	"sort"
	"time"

	"github.com/anthropics/prompthistory/internal/model"
)

// Stats represents aggregated statistics across sessions.
type Stats struct {
	TotalSessions      int                       `json:"total_sessions"`
	TotalMessages      int                       `json:"total_messages"`
	SessionsByProvider map[model.Provider]int    `json:"sessions_by_provider"`
	SessionsByProject  map[string]int            `json:"sessions_by_project"`
	SessionsByDay      map[string]int            `json:"sessions_by_day"`
	FirstSessionTime   time.Time                 `json:"first_session_time,omitempty"`
	LastSessionTime    time.Time                 `json:"last_session_time,omitempty"`
	AvgMessagesPerSession float64               `json:"avg_messages_per_session"`
}

// CalculateStats calculates statistics from a slice of sessions.
func CalculateStats(sessions []model.Session) Stats {
	stats := Stats{
		SessionsByProvider: make(map[model.Provider]int),
		SessionsByProject:  make(map[string]int),
		SessionsByDay:      make(map[string]int),
	}

	if len(sessions) == 0 {
		return stats
	}

	stats.TotalSessions = len(sessions)
	stats.FirstSessionTime = sessions[0].CreatedAt
	stats.LastSessionTime = sessions[0].UpdatedAt

	for _, s := range sessions {
		stats.TotalMessages += s.MessageCount
		stats.SessionsByProvider[s.Provider]++

		project := s.Project
		if project == "" {
			project = "(unknown)"
		}
		stats.SessionsByProject[project]++

		day := s.CreatedAt.Format("2006-01-02")
		stats.SessionsByDay[day]++

		if s.CreatedAt.Before(stats.FirstSessionTime) {
			stats.FirstSessionTime = s.CreatedAt
		}
		if s.UpdatedAt.After(stats.LastSessionTime) {
			stats.LastSessionTime = s.UpdatedAt
		}
	}

	if stats.TotalSessions > 0 {
		stats.AvgMessagesPerSession = float64(stats.TotalMessages) / float64(stats.TotalSessions)
	}

	return stats
}

// TopProjects returns the top N projects by session count.
func (s Stats) TopProjects(n int) []ProjectStats {
	type kv struct {
		Name  string
		Count int
	}

	var sorted []kv
	for name, count := range s.SessionsByProject {
		sorted = append(sorted, kv{name, count})
	}

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Count > sorted[j].Count
	})

	if n > len(sorted) {
		n = len(sorted)
	}

	result := make([]ProjectStats, n)
	for i := 0; i < n; i++ {
		result[i] = ProjectStats{
			Name:         sorted[i].Name,
			SessionCount: sorted[i].Count,
		}
	}

	return result
}

// ProjectStats represents statistics for a single project.
type ProjectStats struct {
	Name         string `json:"name"`
	SessionCount int    `json:"session_count"`
}

// RecentActivity returns session counts for the last N days.
func (s Stats) RecentActivity(days int) []DayActivity {
	result := make([]DayActivity, days)
	now := time.Now()

	for i := 0; i < days; i++ {
		day := now.AddDate(0, 0, -(days - 1 - i))
		dayStr := day.Format("2006-01-02")
		result[i] = DayActivity{
			Date:         dayStr,
			DayOfWeek:    day.Weekday().String()[:3],
			SessionCount: s.SessionsByDay[dayStr],
		}
	}

	return result
}

// DayActivity represents activity for a single day.
type DayActivity struct {
	Date         string `json:"date"`
	DayOfWeek    string `json:"day_of_week"`
	SessionCount int    `json:"session_count"`
}
