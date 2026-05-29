package models

import "time"

type EvidenceTask struct {
	BaseModel
	TaskNo       string    `gorm:"uniqueIndex;size:50;not null" json:"taskNo"`
	CaseNo       string    `gorm:"size:50;not null;index" json:"caseNo"`
	TaskType     string    `gorm:"size:50" json:"taskType"`
	Description  string    `gorm:"type:text" json:"description"`
	Priority     string    `gorm:"size:20" json:"priority"`
	Status       string    `gorm:"size:20;default:'pending'" json:"status"`
	DueDate      time.Time `json:"dueDate"`
	CompletedAt  *time.Time `json:"completedAt"`
	AssignedTo   string    `gorm:"size:100" json:"assignedTo"`
	
	Case DisputeCase `gorm:"foreignKey:CaseNo;references:CaseNo" json:"-"`
}

func (EvidenceTask) TableName() string {
	return "evidence_tasks"
}
