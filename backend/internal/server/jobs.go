package server

import (
	"context"
	"time"

	"github.com/rera/property-platform/backend/internal/config"
	"github.com/rera/property-platform/backend/internal/repositories"
	"github.com/rera/property-platform/backend/internal/services"
	"github.com/rera/property-platform/backend/pkg/logger"
	"gorm.io/gorm"
)

// BackfillAccountIDs gives every account without a NestSpace ID its IDs, in
// the order accounts joined. It runs once at startup; new accounts get theirs
// as they register or sign in.
func BackfillAccountIDs(db *gorm.DB) {
	go func() {
		identity := services.NewIdentityService(repositories.NewIdentityRepository(db))
		if err := identity.Backfill(context.Background()); err != nil {
			logger.Log.Error("could not issue NestSpace IDs to existing accounts", "error", err)
		}
	}()
}

// StartCRMWorker copies enquiries from before the CRM into it once, then on a
// timer sends due follow-up reminders and copies changed leads to Google
// Sheets. It returns a function that stops it.
func StartCRMWorker(cfg *config.Config, db *gorm.DB) func() {
	crm := services.NewCRMService(
		repositories.NewCRMRepository(db),
		repositories.NewUserRepository(db),
		repositories.NewAccountRepository(db),
		repositories.NewPropertyRepository(db),
		cfg,
	)
	interval := time.Duration(cfg.CRM.WorkerIntervalSec) * time.Second

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		if err := crm.Backfill(ctx); err != nil {
			logger.Log.Error("could not copy older enquiries into the CRM", "error", err)
		}
		if interval <= 0 {
			logger.Log.Info("CRM reminders and Google Sheets sync are off (CRM_WORKER_INTERVAL_SECONDS=0)")
			return
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			crm.RunWorker(ctx)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return cancel
}

// StartExpirySweep runs the stale-rental sweep on a timer and returns a function
// that stops it. Rental stock turns over in weeks: a listing nobody has
// confirmed in two months is the fastest way for a rental site to lose a
// renter's trust, so retiring them cannot wait for someone to press a button.
func StartExpirySweep(cfg *config.Config, db *gorm.DB) func() {
	interval := time.Duration(cfg.Rental.SweepIntervalHours) * time.Hour
	if interval <= 0 {
		logger.Log.Info("rental expiry sweep is disabled (RENTAL_SWEEP_INTERVAL_HOURS=0)")
		return func() {}
	}

	expiry := services.NewExpiryService(
		repositories.NewPropertyRepository(db),
		repositories.NewAccountRepository(db),
		cfg.Rental.ResaleListingDays,
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			// Run once at startup so a server that has been down over a weekend
			// does not serve stale listings until the first tick.
			result, err := expiry.Sweep(ctx)
			if err != nil {
				logger.Log.Error("rental expiry sweep failed", "error", err)
			} else if result.Expired > 0 || result.Warned > 0 {
				logger.Log.Info("rental expiry sweep",
					"expired", result.Expired, "warned", result.Warned)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return cancel
}
