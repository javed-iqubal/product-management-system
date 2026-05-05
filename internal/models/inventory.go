package models

import "gorm.io/gorm"

type Inventory struct {
	gorm.Model
	ProductID uint `gorm:"uniqueIndex"`
	Quantity  int
}
