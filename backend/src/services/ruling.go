package services

import (
	"channel-dispute-workbench/src/models"
	"fmt"
	"gorm.io/gorm"
	"time"
)

type RulingService struct {
	db              *gorm.DB
	evidenceService *EvidenceFreezeService
}

func NewRulingService(db *gorm.DB, evidenceService *EvidenceFreezeService) *RulingService {
	return &RulingService{
		db:              db,
		evidenceService: evidenceService,
	}
}

func (s *RulingService) List(page, pageSize int) ([]models.Ruling, int64, error) {
	var rulings []models.Ruling
	var total int64
	
	s.db.Model(&models.Ruling{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := s.db.Offset(offset).Limit(pageSize).Find(&rulings).Error
	
	return rulings, total, err
}

func (s *RulingService) Get(id uint) (*models.Ruling, error) {
	var ruling models.Ruling
	err := s.db.First(&ruling, id).Error
	return &ruling, err
}

func (s *RulingService) Create(ruling *models.Ruling) error {
	return s.db.Create(ruling).Error
}

func (s *RulingService) Update(id uint, ruling *models.Ruling) error {
	return s.db.Model(&models.Ruling{}).Where("id = ?", id).Updates(ruling).Error
}

func (s *RulingService) Confirm(id uint) error {
	var ruling models.Ruling
	if err := s.db.First(&ruling, id).Error; err != nil {
		return err
	}
	
	if ruling.IsConfirmed {
		return fmt.Errorf("ruling already confirmed")
	}
	
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	if err := s.evidenceService.FreezeEvidence(tx, ruling.CaseNo); err != nil {
		tx.Rollback()
		return err
	}
	
	frozenScoreExplainNo, err := s.evidenceService.FreezeScore(tx, ruling.CaseNo)
	if err != nil {
		tx.Rollback()
		return err
	}
	
	ruling.IsConfirmed = true
	ruling.FrozenScoreExplainNo = frozenScoreExplainNo
	ruling.UpdatedAt = time.Now()
	
	if err := tx.Model(&ruling).Updates(map[string]interface{}{
		"is_confirmed":            true,
		"frozen_score_explain_no": frozenScoreExplainNo,
		"updated_at":              time.Now(),
	}).Error; err != nil {
		tx.Rollback()
		return err
	}
	
	if err := tx.Model(&models.DisputeCase{}).
		Where("case_no = ?", ruling.CaseNo).
		Update("current_stage", "已裁定").Error; err != nil {
		tx.Rollback()
		return err
	}
	
	return tx.Commit().Error
}
