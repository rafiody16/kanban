package model

import "time"

type User struct {
	ID 	  		int       `json:"id"`
	Username 	string    `json:"username"`
	Password 	string    `json:"-"`
	Fullname 	string    `json:"fullname"`
	Role 		string    `json:"role"`
	CreatedAt 	time.Time `json:"created_at"`
	DeletedAt 	time.Time `json:"deleted_at"`
}

type Session struct {
	ID        string       `json:"id"`
	UserID    int       `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
}