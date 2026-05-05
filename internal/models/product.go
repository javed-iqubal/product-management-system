package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	SKU         string `gorm:"uniqueIndex;not null"`
	Name        string `gorm:"not null"`
	Description string
	Price       float64 `gorm:"not null"`
	Quantity    int     `gorm:"default:0"`

	CategoryID uint
	Category   Category
}
