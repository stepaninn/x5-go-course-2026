package task

import "time"

type Task struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Title     string    `json:"title" db:"title"`
	Done      bool      `json:"done" db:"done"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreateTaskInput struct {
	Title string `json:"title" db:"title"`
	Done  bool   `json:"done" db:"done"`
}
