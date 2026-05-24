package model

import "time"

type Board struct {
	ID 	  		int       `json:"id"`
	Name  		string    `json:"name"`
	Description string `json:"description"`
	CreatedBy 	int       `json:"created_by"`
	CreatedAt 	time.Time `json:"created_at"`
	DeletedAt 	time.Time `json:"deleted_at"`
	Members 	[]User    `json:"members,omitempty"`
}

type BoardMember struct {
	ID       int `json:"id"`
	BoardID  int `json:"board_id"`
	UserID   int `json:"user_id"`
	Role     string `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
	User     User `json:"user,omitempty"`
}