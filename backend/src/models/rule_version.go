package models

import "time"

type RuleVersion struct {
	BaseModel
	RuleVersionNo         string    `gorm:"uniqueIndex;size:50;not null" json:"ruleVersionNo"`
	Region               string    `gorm:"size:50;index" json:"region"`
	EffectiveFrom        time.Time `json:"effectiveFrom"`
	PartnerProtectionDays int       `json:"partnerProtectionDays"`
	DirectOverrideDays   int       `json:"directOverrideDays"`
	IsActive             bool      `gorm:"default:true" json:"isActive"`
}

func (RuleVersion) TableName() string {
	return "rule_versions"
}
