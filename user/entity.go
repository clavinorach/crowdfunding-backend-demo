package user

import "time"

type User struct {
	ID             int
	Name           string
	Occupation     string
	Email          string `gorm:"uniqueIndex;size:254" json:"-"`
	PasswordHash   string `json:"-"`
	AvatarFileName string
	Role           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
