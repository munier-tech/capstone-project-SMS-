package models

import "time"

type Role string

const (
	RoleAdmin          Role = "ADMIN"
	RoleCashier        Role = "CASHIER"
	RoleStudentAffairs Role = "STUDENT_AFFAIRS"
	RoleStudent        Role = "STUDENT"
)

type User struct {
    ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
    Fullname  string    `json:"fullname"`
    Username  string    `json:"username"`
    Email     string    `json:"email"`
    Role      Role      `json:"role"`
    LastLogin time.Time `json:"lastLogin"`
    Password  string    `json:"-"`
    CreatedAt time.Time `json:"createdAt"`
    UpdatedAt time.Time `json:"updatedAt"`
}