package models

import "time"

type User struct {
	ID   int       `json:"id" db:"id"`
	Name string    `json:"name" db:"name"`
	Dob  time.Time `json:"dob" db:"dob"`
}
