package services

import (
	"channel-dispute-workbench/src/models"
	"gorm.io/gorm"
)

type RegistrationService struct {
	db *gorm.DB
}

func NewRegistrationService(db *gorm.DB) *RegistrationService {
	return &RegistrationService{db: db}
}

func (s *RegistrationService) List(page, pageSize int) ([]models.Registration, int64, error) {
	var registrations []models.Registration
	var total int64
	
	s.db.Model(&models.Registration{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := s.db.Offset(offset).Limit(pageSize).Find(&registrations).Error
	
	return registrations, total, err
}

func (s *RegistrationService) Get(id uint) (*models.Registration, error) {
	var registration models.Registration
	err := s.db.First(&registration, id).Error
	return &registration, err
}

func (s *RegistrationService) Create(registration *models.Registration) error {
	return s.db.Create(registration).Error
}

func (s *RegistrationService) Update(id uint, registration *models.Registration) error {
	return s.db.Model(&models.Registration{}).Where("id = ?", id).Updates(registration).Error
}

func (s *RegistrationService) Delete(id uint) error {
	return s.db.Delete(&models.Registration{}, id).Error
}

func (s *RegistrationService) FreezeByCaseNo(caseNo string) error {
	return s.db.Model(&models.Registration{}).
		Where("case_no = ?", caseNo).
		Update("is_frozen", true).Error
}
