package models

import "gorm.io/gorm"

type URL struct {
	ID           int    `gorm:primaryKey`
	Original_URL string `gorm:not null`
	Short_code   string `gorm:unique;not null`
	Visits       int    `gorm:default:0`
	gorm.Model
}