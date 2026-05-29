package models

type Ruling struct {
	BaseModel
	RulingNo              string `gorm:"uniqueIndex;size:50;not null" json:"rulingNo"`
	CaseNo               string `gorm:"size:50;not null;index" json:"caseNo"`
	OwnerType            string `gorm:"size:50" json:"ownerType"`
	OwnerName            string `gorm:"size:200" json:"ownerName"`
	ReasonNarrative      string `gorm:"type:text" json:"reasonNarrative"`
	FrozenScoreExplainNo string `gorm:"size:50" json:"frozenScoreExplainNo"`
	IsConfirmed          bool   `gorm:"default:false" json:"isConfirmed"`
	
	Case DisputeCase `gorm:"foreignKey:CaseNo;references:CaseNo" json:"-"`
}

func (Ruling) TableName() string {
	return "rulings"
}
