package models

type Location struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	Name      string  `json:"name" gorm:"not null"`
	Address   string  `json:"address" gorm:"not null"`
	Latitude  float64 `json:"latitude" gorm:"not null;uniqueIndex:uniq_lat_long"`
	Longitude float64 `json:"longitude" gorm:"not null;uniqueIndex:uniq_lat_long"`
	Category  string  `json:"category" gorm:"not null"`
}
