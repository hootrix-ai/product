package model

import (
	"log"
	"time"

	"gorm.io/gorm"
)

// SeedCreditDefaults inserts meter rules and packages when tables are empty.
func SeedCreditDefaults(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	now := time.Now().UTC()

	var meterCount int64
	if err := db.Model(&SiteCreditMeterRule{}).Count(&meterCount).Error; err != nil {
		return err
	}
	if meterCount == 0 {
		rules := []SiteCreditMeterRule{
			{Slug: "storage.spans_per_100", Category: "storage", DisplayNameEN: "Trace storage (per 100 spans)", DisplayNameZH: "轨迹存储（每 100 条 span）", Unit: "spans", UnitSize: 100, CreditsPerUnit: 1, Enabled: true, EffectiveFrom: now, SortOrder: 10},
			{Slug: "storage.attachment_gb", Category: "storage", DisplayNameEN: "Attachment storage (Qiniu)", DisplayNameZH: "附件存储（七牛）", Unit: "bytes", UnitSize: 1, CreditsPerUnit: 0, Enabled: true, EffectiveFrom: now, SortOrder: 20},
			{Slug: "ai_agent.tokens", Category: "ai_agent", DisplayNameEN: "Sage LLM tokens", DisplayNameZH: "Sage LLM Token", Unit: "tokens", UnitSize: 1000, CreditsPerUnit: 0, Enabled: true, EffectiveFrom: now, SortOrder: 30},
		}
		if err := db.Create(&rules).Error; err != nil {
			return err
		}
		log.Println("Seeded credit_meter_rules")
	}

	var pkgCount int64
	if err := db.Model(&SiteCreditPackage{}).Count(&pkgCount).Error; err != nil {
		return err
	}
	if pkgCount == 0 {
		pkgs := []SiteCreditPackage{
			{Slug: "starter", Credits: 1000, PriceUSDCents: 1000, PriceCNYCents: 6800, Enabled: true, SortOrder: 1},
			{Slug: "growth", Credits: 5000, PriceUSDCents: 5000, PriceCNYCents: 33800, Enabled: true, SortOrder: 2},
			{Slug: "pro", Credits: 10000, PriceUSDCents: 9000, PriceCNYCents: 62800, SavingsLabelEN: "Save 10%", SavingsLabelZH: "省 10%", Enabled: true, SortOrder: 3},
			{Slug: "scale", Credits: 50000, PriceUSDCents: 40000, PriceCNYCents: 278800, SavingsLabelEN: "Save 20%", SavingsLabelZH: "省 20%", Enabled: true, SortOrder: 4},
		}
		if err := db.Create(&pkgs).Error; err != nil {
			return err
		}
		log.Println("Seeded credit_packages")
	}
	return nil
}

// SyncBillingMeterRules upserts target billing meters and disables legacy slugs on existing databases.
func SyncBillingMeterRules(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	now := time.Now().UTC()
	target := []SiteCreditMeterRule{
		{Slug: "storage.spans_per_100", Category: "storage", DisplayNameEN: "Trace storage (per 100 spans)", DisplayNameZH: "轨迹存储（每 100 条 span）", Unit: "spans", UnitSize: 100, CreditsPerUnit: 1, Enabled: true, EffectiveFrom: now, SortOrder: 10},
		{Slug: "storage.attachment_gb", Category: "storage", DisplayNameEN: "Attachment storage (Qiniu)", DisplayNameZH: "附件存储（七牛）", Unit: "bytes", UnitSize: 1, CreditsPerUnit: 0, Enabled: true, EffectiveFrom: now, SortOrder: 20},
		{Slug: "ai_agent.tokens", Category: "ai_agent", DisplayNameEN: "Sage LLM tokens", DisplayNameZH: "Sage LLM Token", Unit: "tokens", UnitSize: 1000, CreditsPerUnit: 0, Enabled: true, EffectiveFrom: now, SortOrder: 30},
	}
	for _, rule := range target {
		var existing SiteCreditMeterRule
		if err := db.Where("slug = ?", rule.Slug).First(&existing).Error; err == nil {
			if err := db.Model(&existing).Updates(map[string]interface{}{
				"category": rule.Category, "display_name_en": rule.DisplayNameEN, "display_name_zh": rule.DisplayNameZH,
				"unit": rule.Unit, "unit_size": rule.UnitSize, "credits_per_unit": rule.CreditsPerUnit,
				"enabled": true, "sort_order": rule.SortOrder,
			}).Error; err != nil {
				return err
			}
			continue
		}
		if err := db.Create(&rule).Error; err != nil {
			return err
		}
	}
	legacy := []string{"storage.payload_gb", "storage.traces_per_1k", "query.trace_list", "analysis.report", "analysis.security_audit", "ai_agent.insight"}
	return db.Model(&SiteCreditMeterRule{}).Where("slug IN ?", legacy).Update("enabled", false).Error
}

// SyncCreditPackages upserts savings labels on existing databases.
func SyncCreditPackages(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	updates := []struct {
		slug string
		en   string
		zh   string
	}{
		{slug: "pro", en: "Save 10%", zh: "省 10%"},
		{slug: "scale", en: "Save 20%", zh: "省 20%"},
	}
	for _, u := range updates {
		if err := db.Model(&SiteCreditPackage{}).Where("slug = ?", u.slug).Updates(map[string]interface{}{
			"savings_label_en": u.en,
			"savings_label_zh": u.zh,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}
