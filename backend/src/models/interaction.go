package models

import "time"

type Interaction struct {
	BaseModel
	InteractionNo  string    `gorm:"uniqueIndex;size:50;not null" json:"interactionNo"`
	CaseNo         string    `gorm:"size:50;not null;index" json:"caseNo"`
	ActorName      string    `gorm:"size:200" json:"actorName"`
	ActorOrgType   string    `gorm:"size:100" json:"actorOrgType"`
	OccurredAt     time.Time `json:"occurredAt"`
	Channel        string    `gorm:"size:50" json:"channel"`
	EvidenceGrade  string    `gorm:"size:10" json:"evidenceGrade"`
	IsFrozen       bool      `gorm:"default:false" json:"isFrozen"`
	
	Case DisputeCase `gorm:"foreignKey:CaseNo;references:CaseNo" json:"-"`
}

func (Interaction) TableName() string {
	return "interactions"
}
