package services

import (
	"channel-dispute-workbench/src/models"
	"gorm.io/gorm"
)

type InteractionService struct {
	db *gorm.DB
}

func NewInteractionService(db *gorm.DB) *InteractionService {
	return &InteractionService{db: db}
}

func (s *InteractionService) List(page, pageSize int) ([]models.Interaction, int64, error) {
	var interactions []models.Interaction
	var total int64
	
	s.db.Model(&models.Interaction{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := s.db.Offset(offset).Limit(pageSize).Find(&interactions).Error
	
	return interactions, total, err
}

func (s *InteractionService) Get(id uint) (*models.Interaction, error) {
	var interaction models.Interaction
	err := s.db.First(&interaction, id).Error
	return &interaction, err
}

func (s *InteractionService) Create(interaction *models.Interaction) error {
	return s.db.Create(interaction).Error
}

func (s *InteractionService) Update(id uint, interaction *models.Interaction) error {
	return s.db.Model(&models.Interaction{}).Where("id = ?", id).Updates(interaction).Error
}

func (s *InteractionService) Delete(id uint) error {
	return s.db.Delete(&models.Interaction{}, id).Error
}

func (s *InteractionService) FreezeByCaseNo(caseNo string) error {
	return s.db.Model(&models.Interaction{}).
		Where("case_no = ?", caseNo).
		Update("is_frozen", true).Error
}
