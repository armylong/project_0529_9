package models

import "time"

type Registration struct {
	BaseModel
	RegNo               string    `gorm:"uniqueIndex;size:50;not null" json:"regNo"`
	CaseNo              string    `gorm:"size:50;not null;index" json:"caseNo"`
	PartnerName         string    `gorm:"size:200" json:"partnerName"`
	RegisteredAt        time.Time `json:"registeredAt"`
	ProtectionExpiresAt time.Time `json:"protectionExpiresAt"`
	ContactHashMatched  bool      `json:"contactHashMatched"`
	IsFrozen            bool      `gorm:"default:false" json:"isFrozen"`
	
	Case DisputeCase `gorm:"foreignKey:CaseNo;references:CaseNo" json:"-"`
}

func (Registration) TableName() string {
	return "registrations"
}
