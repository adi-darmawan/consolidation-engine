package models

import (
	"time"
)

type ConsolidationGroup struct {
	ID               string    `gorm:"primaryKey;type:varchar(50)" json:"id"`
	CustomerID       string    `gorm:"type:varchar(50);index" json:"customer_id"`
	ZipCode          string    `gorm:"type:varchar(20);index" json:"zip_code"`
	Address          string    `gorm:"type:text" json:"address"`
	HubID            string    `gorm:"type:varchar(50);index" json:"hub_id"`
	TemperatureClass string    `gorm:"type:varchar(20)" json:"temperature_class"` // DRY, CHILLED, FROZEN
	ServiceType      string    `gorm:"type:varchar(50)" json:"service_type"`      // REGULAR, SAMEDAY
	TotalWeight      float64   `json:"total_weight"`
	TotalVolume      float64   `json:"total_volume"`
	Status           string    `gorm:"type:varchar(50);default:'OPEN'" json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Order struct {
	ID                   uint       `gorm:"primaryKey" json:"id"`
	StoreName            string     `gorm:"type:varchar(100)" json:"store_name" binding:"required"`
	CustomerID           string     `gorm:"type:varchar(50);index" json:"customer_id" binding:"required"`
	Address              string     `gorm:"type:text" json:"address" binding:"required"`
	ZipCode              string     `gorm:"type:varchar(20);index" json:"zip_code" binding:"required"`
	ItemName             string     `gorm:"type:varchar(255)" json:"item_name" binding:"required"`
	Quantity             int        `json:"quantity" binding:"required,gt=0"`
	HubID                string     `gorm:"type:varchar(50);index" json:"hub_id" binding:"required"`
	
	// Fitur Tambahan Logistik Enterprise
	Weight               float64    `json:"weight" binding:"required,gt=0"`             // Berat dalam KG
	Volume               float64    `json:"volume" binding:"required,gt=0"`             // Dimensi (P x L x T) dalam cm3
	TemperatureClass     string     `gorm:"type:varchar(20)" json:"temperature_class" binding:"required"`
	ServiceType          string     `gorm:"type:varchar(50)" json:"service_type" binding:"required"`
	CutOffTime           time.Time  `json:"cut_off_time" binding:"required"`            // SLA/Batas waktu harus dikirim
	
	Status               string     `gorm:"type:varchar(50);default:'PENDING'" json:"status"`
	ConsolidationGroupID *string    `gorm:"type:varchar(50);index" json:"consolidation_group_id,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type WarehouseInstruction struct {
	ConsolidationGroupID string   `json:"consolidation_group_id"`
	CustomerID           string   `json:"customer_id"`
	DestinationAddress   string   `json:"destination_address"`
	HubID                string   `json:"hub_id"`
	Items                []string `json:"items"`
	TotalWeight          float64  `json:"total_weight"`
	PackagingSuggestion  string   `json:"packaging_suggestion"` // Rekomendasi bungkus
	Message              string   `json:"message"`
}