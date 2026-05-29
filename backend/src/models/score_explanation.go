package models

type ScoreExplanation struct {
	BaseModel
	ScoreExplainNo    string  `gorm:"uniqueIndex;size:50;not null" json:"scoreExplainNo"`
	CaseNo           string  `gorm:"size:50;not null;index" json:"caseNo"`
	RuleVersionNo    string  `gorm:"size:50;not null;index" json:"ruleVersionNo"`
	RegistrationScore float64 `json:"registrationScore"`
	InteractionScore  float64 `json:"interactionScore"`
	TerritoryScore    float64 `json:"territoryScore"`
	TotalScore        float64 `json:"totalScore"`
	PenaltyReason     string  `gorm:"type:text" json:"penaltyReason"`
	IsFrozen          bool    `gorm:"default:false" json:"isFrozen"`
	
	Case       DisputeCase `gorm:"foreignKey:CaseNo;references:CaseNo" json:"-"`
	RuleVersion RuleVersion `gorm:"foreignKey:RuleVersionNo;references:RuleVersionNo" json:"-"`
}

func (ScoreExplanation) TableName() string {
	return "score_explanations"
}
