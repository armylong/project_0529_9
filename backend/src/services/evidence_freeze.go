package services

import (
	"channel-dispute-workbench/src/models"
	"fmt"
	"gorm.io/gorm"
	"time"
)

type EvidenceFreezeService struct {
	db *gorm.DB
}

func NewEvidenceFreezeService(db *gorm.DB) *EvidenceFreezeService {
	return &EvidenceFreezeService{db: db}
}

func (s *EvidenceFreezeService) FreezeEvidence(tx *gorm.DB, caseNo string) error {
	if err := tx.Model(&models.Registration{}).
		Where("case_no = ?", caseNo).
		Update("is_frozen", true).Error; err != nil {
		return err
	}
	
	if err := tx.Model(&models.Interaction{}).
		Where("case_no = ?", caseNo).
		Update("is_frozen", true).Error; err != nil {
		return err
	}
	
	return nil
}

func (s *EvidenceFreezeService) FreezeScore(tx *gorm.DB, caseNo string) (string, error) {
	var scoreExplanation models.ScoreExplanation
	if err := tx.Where("case_no = ?", caseNo).
		Order("created_at DESC").
		First(&scoreExplanation).Error; err != nil {
		return "", err
	}
	
	if err := tx.Model(&scoreExplanation).Update("is_frozen", true).Error; err != nil {
		return "", err
	}
	
	return scoreExplanation.ScoreExplainNo, nil
}

func (s *EvidenceFreezeService) CreateEvidenceTask(caseNo string, taskType string, description string, priority string) error {
	taskNo := fmt.Sprintf("TASK%s", time.Now().Format("20060102150405"))
	
	task := &models.EvidenceTask{
		TaskNo:      taskNo,
		CaseNo:      caseNo,
		TaskType:    taskType,
		Description: description,
		Priority:    priority,
		Status:      "pending",
		DueDate:     time.Now().AddDate(0, 0, 7),
	}
	
	return s.db.Create(task).Error
}

func (s *EvidenceFreezeService) GetTasksByCaseNo(caseNo string) ([]models.EvidenceTask, error) {
	var tasks []models.EvidenceTask
	err := s.db.Where("case_no = ?", caseNo).Find(&tasks).Error
	return tasks, err
}

func (s *EvidenceFreezeService) CompleteTask(taskId uint) error {
	now := time.Now()
	return s.db.Model(&models.EvidenceTask{}).
		Where("id = ?", taskId).
		Updates(map[string]interface{}{
			"status":       "completed",
			"completed_at": now,
		}).Error
}
