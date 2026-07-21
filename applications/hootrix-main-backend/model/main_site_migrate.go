package model

import "gorm.io/gorm"

func ensurePostgresExtensions(db *gorm.DB) error {
	if db == nil || db.Dialector.Name() != "postgres" {
		return nil
	}
	return db.Exec("CREATE EXTENSION IF NOT EXISTS citext").Error
}

// MigrateMainSiteModels 主站控制平面相关表（PostgreSQL 下由 bootstrap 调用）。
func MigrateMainSiteModels(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	if err := ensurePostgresExtensions(db); err != nil {
		return err
	}
	if err := runPreAutoMigrateMigrations(db); err != nil {
		return err
	}
	if err := db.AutoMigrate(
		&SiteUser{},
		&SiteWorkspace{},
		&SiteWorkspaceMember{},
		&SiteAPIKey{},
		&SiteAccountToken{},
		&SiteOAuthIdentity{},
		&SiteAnnouncement{},
		&SiteCreditLedger{},
		&SiteUserCreditAccount{},
		&SiteReferralCode{},
		&SiteCreditMeterRule{},
		&SiteCreditPackage{},
		&SiteCreditPaymentOrder{},
		&SageAnalysisJob{},
		&SageAnalysisResult{},
		&SageRecommendation{},
		&SageConversation{},
		&SageMessage{},
	); err != nil {
		return err
	}
	return runPostAutoMigrateMigrations(db)
}

// MigrateMainSiteModelsWithSeed runs AutoMigrate then seeds credit defaults.
func MigrateMainSiteModelsWithSeed(db *gorm.DB) error {
	if err := MigrateMainSiteModels(db); err != nil {
		return err
	}
	if err := SeedCreditDefaults(db); err != nil {
		return err
	}
	if err := SyncBillingMeterRules(db); err != nil {
		return err
	}
	return SyncCreditPackages(db)
}

