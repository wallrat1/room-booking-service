package entity

import "time"

type UserRole string

const (
	UserRoleAdmin UserRole = "admin"
	UserRoleUser  UserRole = "user"
)

type User struct {
	ID        string
	Email     string
	Hpassword string
	Role      UserRole
	CreatedAt *time.Time
}
