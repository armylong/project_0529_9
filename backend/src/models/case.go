package models

type DisputeCase struct {
	BaseModel
	CaseNo       string `gorm:"uniqueIndex;size:50;not null" json:"caseNo"`
	LeadAlias    string `gorm:"size:100" json:"leadAlias"`
	Region       string `gorm:"size:50;index" json:"region"`
	ProductLine  string `gorm:"size:100" json:"productLine"`
	OpenedBy     string `gorm:"size:100" json:"openedBy"`
	CurrentStage string `gorm:"size:50;index" json:"currentStage"`
	
	Registrations      []Registration      `gorm:"foreignKey:CaseNo;references:CaseNo" json:"registrations,omitempty"`
	Interactions       []Interaction       `gorm:"foreignKey:CaseNo;references:CaseNo" json:"interactions,omitempty"`
	ScoreExplanations  []ScoreExplanation  `gorm:"foreignKey:CaseNo;references:CaseNo" json:"scoreExplanations,omitempty"`
	Rulings            []Ruling            `gorm:"foreignKey:CaseNo;references:CaseNo" json:"rulings,omitempty"`
}

func (DisputeCase) TableName() string {
	return "dispute_cases"
}
