package models

import "time"

type Teachers struct {
    ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
    Name        string `gorm:"uniqueIndex;not null" json:"name"`
    PhoneNumber string `gorm:"uniqueIndex;not null" json:"phoneNumber"`

    Class []Class `gorm:"many2many:class_teachers;" json:"classes"`

    CreatedAt time.Time `json:"createdAt"`
    UpdatedAt time.Time `json:"updatedAt"`
}