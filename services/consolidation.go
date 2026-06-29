package services

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/adi-darmawan/consolidation-engine/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ConsolidationService struct {
	db *gorm.DB
}

func NewConsolidationService(db *gorm.DB) *ConsolidationService {
	return &ConsolidationService{db: db}
}

func normalizeAddress(addr string) string {
	r := strings.NewReplacer(" ", "", " ", "", "-", "", "−", "")
	return strings.ToLower(r.Replace(addr))
}

// Algoritma Smart Packaging berdasarkan Total Volume (cm3)
func determinePackaging(totalVolume float64) string {
	if totalVolume > 50000 {
		return "Kardus Size L (Besar)"
	} else if totalVolume > 20000 {
		return "Kardus Size M (Sedang)"
	} else if totalVolume > 5000 {
		return "Kardus Size S (Kecil)"
	}
	return "Polybag (Plastik Bubble Mailer)"
}

func (s *ConsolidationService) ProcessConsolidation() ([]models.WarehouseInstruction, error) {
	var pendingOrders []models.Order
	var instructions []models.WarehouseInstruction

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		} else if tx.Error == nil { // <-- INI YANG TADI BIKIN ERROR KARENA TURUN BARIS
			tx.Rollback()
		}
	}()

	err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where("status = ?", "PENDING").Find(&pendingOrders).Error
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	if len(pendingOrders) == 0 {
		tx.Commit()
		return instructions, nil
	}

	// GROUPING: Dikunci ketat berdasarkan Customer, Hub, Alamat, SUHU, dan LAYANAN
	groupMap := make(map[string][]models.Order)
	for _, order := range pendingOrders {
		cleanAddr := normalizeAddress(order.Address)
		key := fmt.Sprintf("%s-%s-%s-%s-%s-%s",
			order.CustomerID, order.HubID, cleanAddr, order.ZipCode, order.TemperatureClass, order.ServiceType)
		groupMap[key] = append(groupMap[key], order)
	}

	for _, orders := range groupMap {
		var totalWeight, totalVolume float64
		earliestCutOff := orders[0].CutOffTime
		var orderIDs []uint
		var itemNames []string

		for _, o := range orders {
			if o.CutOffTime.Before(earliestCutOff) {
				earliestCutOff = o.CutOffTime
			}
			totalWeight += o.Weight
			totalVolume += o.Volume
			orderIDs = append(orderIDs, o.ID)
			itemNames = append(itemNames, fmt.Sprintf("%s (x%d)", o.ItemName, o.Quantity))
		}

		if len(orders) > 1 {
			var existingGroup models.ConsolidationGroup
			err := tx.Where("customer_id = ? AND hub_id = ? AND status = ? AND temperature_class = ? AND service_type = ?",
				orders[0].CustomerID, orders[0].HubID, "OPEN", orders[0].TemperatureClass, orders[0].ServiceType).First(&existingGroup).Error

			var groupID string
			if err == gorm.ErrRecordNotFound {
				seed := fmt.Sprintf("%s-%s-%d", orders[0].CustomerID, orders[0].HubID, orders[0].ID)
				hash := md5.Sum([]byte(seed))
				groupID = fmt.Sprintf("CNS-%s", hex.EncodeToString(hash[:4]))

				newGroup := models.ConsolidationGroup{
					ID:               groupID,
					CustomerID:       orders[0].CustomerID,
					ZipCode:          orders[0].ZipCode,
					Address:          orders[0].Address,
					HubID:            orders[0].HubID,
					TemperatureClass: orders[0].TemperatureClass,
					ServiceType:      orders[0].ServiceType,
					TotalWeight:      totalWeight,
					TotalVolume:      totalVolume,
					Status:           "OPEN",
				}
				if err := tx.Create(&newGroup).Error; err != nil {
					tx.Rollback()
					return nil, err
				}
			} else if err == nil {
				groupID = existingGroup.ID
				// Update akumulasi berat & volume kantong lama
				tx.Model(&existingGroup).Updates(map[string]interface{}{
					"total_weight": existingGroup.TotalWeight + totalWeight,
					"total_volume": existingGroup.TotalVolume + totalVolume,
				})
			} else {
				tx.Rollback()
				return nil, err
			}

			// Eksekusi penggabungan
			err = tx.Model(&models.Order{}).Where("id IN ?", orderIDs).
				Updates(map[string]interface{}{
					"status":                 "HOLD_CONSOLIDATED",
					"consolidation_group_id": groupID,
				}).Error
			if err != nil {
				tx.Rollback()
				return nil, err
			}

			instructions = append(instructions, models.WarehouseInstruction{
				ConsolidationGroupID: groupID,
				CustomerID:           orders[0].CustomerID,
				DestinationAddress:   orders[0].Address,
				HubID:                orders[0].HubID,
				Items:                itemNames,
				TotalWeight:          totalWeight,
				PackagingSuggestion:  determinePackaging(totalVolume), // Rekomendasi Bungkus Otomatis
				Message:              fmt.Sprintf("AMANKAN PAKET! Layanan: %s | Suhu: %s", orders[0].ServiceType, orders[0].TemperatureClass),
			})

		} else {
			// LOGIKA SLA
			if time.Until(orders[0].CutOffTime) < 2*time.Hour {
				err = tx.Model(&orders[0]).Updates(map[string]interface{}{"status": "SINGLE_READY"}).Error
				if err != nil {
					tx.Rollback()
					return nil, err
				}
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	return instructions, nil
}