package services

import (
	"channel-dispute-workbench/src/models"
	"gorm.io/gorm"
)

type CaseService struct {
	db *gorm.DB
}

func NewCaseService(db *gorm.DB) *CaseService {
	return &CaseService{db: db}
}

func (s *CaseService) List(page, pageSize int) ([]models.DisputeCase, int64, error) {
	var cases []models.DisputeCase
	var total int64
	
	s.db.Model(&models.DisputeCase{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := s.db.Offset(offset).Limit(pageSize).Find(&cases).Error
	
	return cases, total, err
}

func (s *CaseService) Get(id uint) (*models.DisputeCase, error) {
	var case_ models.DisputeCase
	err := s.db.Preload("Registrations").Preload("Interactions").First(&case_, id).Error
	return &case_, err
}

func (s *CaseService) GetByCaseNo(caseNo string) (*models.DisputeCase, error) {
	var case_ models.DisputeCase
	err := s.db.Where("case_no = ?", caseNo).
		Preload("Registrations").
		Preload("Interactions").
		First(&case_).Error
	return &case_, err
}

func (s *CaseService) Create(case_ *models.DisputeCase) error {
	return s.db.Create(case_).Error
}

func (s *CaseService) Update(id uint, case_ *models.DisputeCase) error {
	return s.db.Model(&models.DisputeCase{}).Where("id = ?", id).Updates(case_).Error
}

func (s *CaseService) Delete(id uint) error {
	return s.db.Delete(&models.DisputeCase{}, id).Error
}

func (s *CaseService) GetRegistrations(caseNo string) ([]models.Registration, error) {
	var registrations []models.Registration
	err := s.db.Where("case_no = ?", caseNo).Find(&registrations).Error
	return registrations, err
}

func (s *CaseService) GetInteractions(caseNo string) ([]models.Interaction, error) {
	var interactions []models.Interaction
	err := s.db.Where("case_no = ?", caseNo).Find(&interactions).Error
	return interactions, err
}

func (s *CaseService) GetTimeline(caseNo string) (map[string]interface{}, error) {
	registrations, err := s.GetRegistrations(caseNo)
	if err != nil {
		return nil, err
	}
	
	interactions, err := s.GetInteractions(caseNo)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{
		"registrations": registrations,
		"interactions":  interactions,
	}, nil
}
