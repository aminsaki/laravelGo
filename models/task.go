package models

import (
	"app/enums"
	"time"
)

type Task struct {
	ID          int64            `json:"id"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	UserID      int64            `json:"user_id"`
	Content     string           `json:"content"`
	Status      enums.TaskStatus `json:"status"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}
