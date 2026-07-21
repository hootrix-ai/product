package bootstrap

import (
	"context"
	"log"
	"time"

	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/service/sitecredit"
	"hootrix-main-backend/service/sitepayment"
)

func startCreditMaintenanceLoops() {
	go func() {
		ctx := context.Background()
		runCreditMaintenance(ctx)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			runCreditMaintenance(ctx)
		}
	}()
}

func runCreditMaintenance(ctx context.Context) {
	if resource.DB == nil {
		return
	}
	if err := sitecredit.ExpireLots(ctx, resource.DB); err != nil {
		log.Printf("[credits] ExpireLots: %v", err)
	}
	if err := sitepayment.ExpirePendingOrders(ctx, resource.DB); err != nil {
		log.Printf("[credits] ExpirePendingOrders: %v", err)
	}
}
