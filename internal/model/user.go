package model

import "time"

type User struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	WWID      string    `json:"wwid" gorm:"column:wwid;size:6;not null;uniqueIndex"`
	Name      string    `json:"name" gorm:"size:100;not null"`
	Email     string    `json:"email" gorm:"size:255;not null;uniqueIndex"`
	IsActive  bool      `json:"isActive" gorm:"not null;default:true"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
