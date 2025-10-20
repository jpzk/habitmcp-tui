package models

import (
	"encoding/json"
	"time"
)

type CustomTime struct {
	time.Time
}

func (ct *CustomTime) UnmarshalJSON(b []byte) error {
	s := string(b)
	s = s[1 : len(s)-1]

	layouts := []string{
		"2006-01-02T15:04:05.999999",
		"2006-01-02T15:04:05",
		time.RFC3339,
		time.RFC3339Nano,
	}

	var err error
	for _, layout := range layouts {
		ct.Time, err = time.Parse(layout, s)
		if err == nil {
			return nil
		}
	}

	return err
}

func (ct CustomTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(ct.Time.Format(time.RFC3339))
}

type User struct {
	ID        int        `json:"id"`
	Username  string     `json:"username"`
	Color     string     `json:"color"`
	CreatedAt CustomTime `json:"created_at"`
}

type Token struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

type HabitCompletion struct {
	ID        int    `json:"id"`
	HabitID   int    `json:"habit_id"`
	Date      string `json:"date"`
	CreatedAt string `json:"created_at"`
}

type HabitStats struct {
	TotalCompletions int     `json:"total_completions"`
	CurrentStreak    int     `json:"current_streak"`
	LongestStreak    int     `json:"longest_streak"`
	CompletionRate   float64 `json:"completion_rate"`
}

type Habit struct {
	ID          int               `json:"id"`
	Name        string            `json:"name"`
	Description *string           `json:"description,omitempty"`
	Icon        string            `json:"icon"`
	CreatedAt   CustomTime        `json:"created_at"`
	Completions []HabitCompletion `json:"completions"`
	Stats       *HabitStats       `json:"stats"`
}

type HabitCreate struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type HabitUpdate struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Icon        *string `json:"icon,omitempty"`
}

func (h *Habit) IsCompletedOn(date string) bool {
	for _, c := range h.Completions {
		if c.Date == date {
			return true
		}
	}
	return false
}

func (h *Habit) IsCompletedToday() bool {
	today := time.Now().Format("2006-01-02")
	return h.IsCompletedOn(today)
}
