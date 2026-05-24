package model

import "time"

type Task struct {
	ID           int       	`json:"id"`
	BoardID      int       	`json:"board_id"`
	Title        string    	`json:"title"`
	Description  string    	`json:"description"`
	Status       string    	`json:"status"`
	Priority     string    	`json:"priority"`
	CreatedBy    int       	`json:"created_by"`
	AssignedTo   *int       `json:"assigned_to"`
	DueDate      *time.Time `json:"due_date"`
	CreatedAt    time.Time 	`json:"created_at"`
	UpdatedAt    time.Time 	`json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
	AssignedUser *User 		`json:"assigned_user,omitempty"`
}

type TaskLog struct {
	ID        int       `json:"id"`
	TaskID    int       `json:"task_id"`
	TaskTitle string    `json:"task_title,omitempty"`
	UserID    int       `json:"user_id"`
	UserFullname string    `json:"user_fullname,omitempty"`
	Action    string    `json:"action"`
	Note	  string    `json:"note"`
	Timestamp    time.Time `json:"timestamp"`
}