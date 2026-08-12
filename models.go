// models.go
package main

import (
	"strings"
	"time"
)

type Date time.Time

func (d Date) MarshalJSON() ([]byte, error) {
	t := time.Time(d)
	return []byte(`"` + t.Format("2006-01-02") + `"`), nil
}

func (d *Date) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return err
	}
	*d = Date(t)
	return nil
}

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

type StreakActivity struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	StreakCount   int    `json:"streak_count"`
	PreviousDate  string `json:"previous_date"`
	FreezeCount   int    `json:"freeze_count"`
	LongestStreak int    `json:"longest_streak"`
	Is_Active     bool   `json:"is_active"`
}
