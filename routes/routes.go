package routes

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/adi-darmawan/consolidation-engine/config"
	"github.com/adi-darmawan/consolidation-engine/controllers"
	"github.com/adi-darmawan/consolidation-engine/models"
	"github.com/gin-gonic/gin"
)

func SetupRouter(consolidationCtrl *controllers.ConsolidationController) *gin.Engine {
	r := gin.Default()

	v1 := r.Group("/api/v1")
	{
		v1.POST("/consolidation/trigger", consolidationCtrl.TriggerConsolidation)

		v1.POST("/order/dummy", func(c *gin.Context) {
			var order models.Order
			if err := c.ShouldBindJSON(&order); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid", "error": err.Error()})
				return
			}
			if err := config.DB.Create(&order).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal simpan"})
				return
			}
			c.JSON(http.StatusOK, gin.H{"status": "success", "data": order})
		})

		// ENDPOINT BARU: MESIN PENYUNTIK MASSAL (SEEDER)
		v1.POST("/order/seed", func(c *gin.Context) {
			var orders []models.Order
			rng := rand.New(rand.NewSource(time.Now().UnixNano()))

			customers := []string{"CUST-A", "CUST-B", "CUST-C", "CUST-D", "CUST-E"}
			addresses := []string{"Apartemen Melati", "Jalan Sudirman 99", "Setagaya-ku Tokyo", "Shibuya Tokyo"}
			zips := []string{"10001", "12000", "154-0001", "150-0002"}
			temps := []string{"DRY", "FROZEN", "CHILLED"}
			services := []string{"REGULAR", "SAMEDAY"}
			hubs := []string{"HUB-JKT", "HUB-TOKYO-01"}

			// Generate 500 Data Random
			for i := 1; i <= 500; i++ {
				// 20% peluang paket panik (SLA sisa 1 jam)
				cutOff := time.Now().Add(time.Duration(rng.Intn(48)+2) * time.Hour)
				if rng.Float32() < 0.20 {
					cutOff = time.Now().Add(1 * time.Hour)
				}

				orders = append(orders, models.Order{
					StoreName:        fmt.Sprintf("Toko Random %d", rng.Intn(100)),
					CustomerID:       customers[rng.Intn(len(customers))],
					Address:          addresses[rng.Intn(len(addresses))],
					ZipCode:          zips[rng.Intn(len(zips))],
					ItemName:         fmt.Sprintf("Barang %d", i),
					Quantity:         rng.Intn(5) + 1,
					HubID:            hubs[rng.Intn(len(hubs))],
					Weight:           float64(rng.Intn(5) + 1),
					Volume:           float64((rng.Intn(10) + 1) * 1000),
					TemperatureClass: temps[rng.Intn(len(temps))],
					ServiceType:      services[rng.Intn(len(services))],
					CutOffTime:       cutOff,
					Status:           "PENDING",
				})
			}

			// Bulk Insert 500 data langsung ke DB (Ngebut!)
			if err := config.DB.Create(&orders).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": err.Error()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"status":  "success",
				"message": "500 Data Random sukses disuntikkan ke gudang!",
			})
		})
	}

	return r
}