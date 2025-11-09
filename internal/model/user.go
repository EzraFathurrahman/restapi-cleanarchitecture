package model

import (
	"errors"
	"time"
)

type User struct {
	ID        string
	Username  string
	Password  string
	Email     string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}

func (u *User) Validate() error {
	if u.Email == "" {
		return errors.New("email is required")
	}
	if !isValidEmail(u.Email) {
		return errors.New("Invalid email format")
	}
}
func isActive(status 


)