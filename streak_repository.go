// StreakActivity_repository.go
package main

import (
	"database/sql"
	"fmt"
	"time"
)

type StreakActivityRepository interface {
	Create(c *StreakActivity) (int, error)
	GetByID(id int) (StreakActivity, error)
	GetAll() ([]StreakActivity, error)
	Update(c StreakActivity) error
	Delete(id int) error
	ArchiveStreak(c StreakActivity) error
}

type StreakActivityRepo struct {
	db *sql.DB
}

func NewStreakActivityRepo(db *sql.DB) *StreakActivityRepo {
	return &StreakActivityRepo{db: db}
}

// normalizes a time.Time down to just Y-M-D at midnight, in a given location
func toDateOnly(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// checks if lastDate is exactly the day before today
func isYesterday(lastDate, today time.Time, loc *time.Location) bool {
	last := toDateOnly(lastDate, loc)
	now := toDateOnly(today, loc)
	yesterday := now.AddDate(0, 0, -1)
	return last.Equal(yesterday)
}

func (r *StreakActivityRepo) Create(c *StreakActivity) (int, error) {
	query := `INSERT INTO streakactivity (name, streak_count, previous_date) VALUES ($1, $2, $3) RETURNING id`

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	c.PreviousDate = today.Format("2006-01-02")
	fmt.Println("PreviousDate:", c.PreviousDate)
	var id int
	err := r.db.QueryRow(query, c.Name, c.StreakCount, c.PreviousDate).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create StreakActivity: %w", err)
	}
	return id, nil
}

func (r *StreakActivityRepo) GetByID(id int) (StreakActivity, error) {
	query := `SELECT id, name, streak_count, previous_date, freeze_count, longest_streak FROM streakactivity WHERE id = $1`
	var c StreakActivity
	err := r.db.QueryRow(query, id).Scan(&c.ID, &c.Name, &c.StreakCount, &c.PreviousDate, &c.FreezeCount, &c.LongestStreak)
	if err != nil {
		if err == sql.ErrNoRows {
			return StreakActivity{}, fmt.Errorf("Streak Activity %d not found", id)
		}
		return StreakActivity{}, err
	}
	return c, nil
}

func (r *StreakActivityRepo) GetAll() ([]StreakActivity, error) {
	rows, err := r.db.Query(`SELECT id, name, streak_count, previous_date, freeze_count, longest_streak FROM streakactivity ORDER BY id`)
	if err != nil {
		fmt.Println("Error querying streakactivity:", err)
		return nil, err
	}
	defer rows.Close()

	var streakActivities []StreakActivity
	for rows.Next() {
		var c StreakActivity
		if err := rows.Scan(&c.ID, &c.Name, &c.StreakCount, &c.PreviousDate, &c.FreezeCount, &c.LongestStreak); err != nil {
			fmt.Println("Error scanning streakactivity row:", err)
			return nil, err
		}
		streakActivities = append(streakActivities, c)
	}
	return streakActivities, rows.Err()
}

func (r *StreakActivityRepo) Update(c StreakActivity) error {
	loc := time.Local

	var existing StreakActivity
	err := r.db.QueryRow(
		`SELECT id, name, streak_count, previous_date, freeze_count, longest_streak FROM streakactivity WHERE id=$1`,
		c.ID,
	).Scan(&existing.ID, &existing.Name, &existing.StreakCount, &existing.PreviousDate, &existing.FreezeCount, &existing.LongestStreak)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("streak activity %d not found", c.ID)
		}
		return err
	}

	// parse the stored string into a time.Time
	lastDateParsed, err := time.Parse("2006-01-02", existing.PreviousDate)
	if err != nil {
		return fmt.Errorf("invalid previous_date format: %w", err)
	}

	today := toDateOnly(time.Now(), loc)
	lastDate := toDateOnly(lastDateParsed, loc)

	var newStreak int
	var freezeCount int
	switch {
	case lastDate.Equal(today):
		newStreak = existing.StreakCount
		freezeCount = existing.FreezeCount
	case isYesterday(lastDateParsed, time.Now(), loc):
		newStreak = existing.StreakCount + 1
	default:
		if existing.FreezeCount > 0 && existing.StreakCount != 0 {
			freezeCount = existing.FreezeCount - 1
			newStreak = existing.StreakCount
		} else {
			freezeCount = 2
			newStreak = 0
		}
	}

	var longestStreak int
	if newStreak > existing.LongestStreak {
		longestStreak = newStreak
	} else {
		longestStreak = existing.LongestStreak
	}

	result, err := r.db.Exec(
		`UPDATE streakactivity SET name=$1, streak_count=$2, previous_date=$3, freeze_count=$4, longest_streak=$5 WHERE id=$6`,
		c.Name, newStreak, today.Format("2006-01-02"), freezeCount, longestStreak, c.ID,
	)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("streak activity %d not found", c.ID)
	}
	return nil
}

func (r *StreakActivityRepo) Delete(id int) error {
	result, err := r.db.Exec(`DELETE FROM streakactivity WHERE id=$1`, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("Streak Activity %d not found", id)
	}
	return nil
}

func (r *StreakActivityRepo) ArchiveStreak(c StreakActivity) error {
	var existing StreakActivity
	err := r.db.QueryRow(
		`SELECT id, name, streak_count, previous_date, freeze_count, longest_streak, is_active FROM streakactivity WHERE id=$1`,
		c.ID).Scan(&existing.ID, &existing.Name, &existing.StreakCount, &existing.PreviousDate, &existing.FreezeCount, &existing.LongestStreak, &existing.Is_Active)

	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("streak activity %d not found", c.ID)
		}
		return err
	}

	if !existing.Is_Active {
		existing.Is_Active = true
	} else {
		existing.Is_Active = false
	}

	result, err := r.db.Exec(
		`UPDATE streakactivity SET name=$1, streak_count=$2, previous_date=$3, freeze_count=$4, longest_streak=$5, is_active=$6 WHERE id=$7`,
		existing.Name, existing.StreakCount, existing.PreviousDate, existing.FreezeCount, existing.LongestStreak, existing.Is_Active, existing.ID,
	)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("streak activity %d not found", c.ID)
	}

	return nil

}
