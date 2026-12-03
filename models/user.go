package models

type User struct {
	ID      uint   `json:"id" gorm:"primaryKey"`
	Name    string `json:"name" binding:"required" gorm:"size:100;not null"`
	Surname string `json:"surname" binding:"required" gorm:"size:100;not null"`
	Email   string `json:"email" binding:"required,email" gorm:"size:255;not null;uniqueIndex"`
}
