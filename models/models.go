package models

import "time"

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"size:100"`
	Email     string `gorm:"uniqueIndex;size:100"`
	Role      string `gorm:"size:50;default:'customer'"`
	CreatedAt time.Time
}

type Event struct {
	ID          uint   `gorm:"primaryKey"`
	Title       string `gorm:"size:200"`
	Description string
	Date        time.Time
	CreatedAt   time.Time
}

type Booking struct {
	ID        uint  `gorm:"primaryKey"`
	UserID    uint  `gorm:"index"`
	EventID   uint  `gorm:"index"`
	User      User  `gorm:"foreignKey:UserID"`
	Event     Event `gorm:"foreignKey:EventID"`
	CreatedAt time.Time
}
