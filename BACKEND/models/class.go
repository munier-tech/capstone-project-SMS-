package models

import "time"

type Class struct {
    ID           uint   `gorm:"primaryKey" json:"id"`
    ClassName    string `gorm:"uniqueIndex;not null" json:"classname"`
    ClassCode    string `gorm:"uniqueIndex;not null" json:"classcode"`
    AcademicYear string `gorm:"not null" json:"academicyear"`
    Section      string `gorm:"not null" json:"section"`
    Shift        string `gorm:"not null" json:"shift"`

    CreatedById uint  `gorm:"not null" json:"createdById"`
    UpdatedById *uint `json:"updatedById"`

    Teacher []Teachers `gorm:"many2many:class_teachers;" json:"teachers"`

    CreatedBy  *User `gorm:"foreignKey:CreatedById" json:"createdBy"`
    UpdatedBy  *User `gorm:"foreignKey:UpdatedById" json:"updatedBy"`

    CreatedAt time.Time `json:"createdAt"`
    UpdatedAt time.Time `json:"updatedAt"`
}