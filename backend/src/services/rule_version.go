package services

import (
	"channel-dispute-workbench/src/models"
	"gorm.io/gorm"
)

type RuleVersionService struct {
	db *gorm.DB
}

func NewRuleVersionService(db *gorm.DB) *RuleVersionService {
	return &RuleVersionService{db: db}
}

func (s *RuleVersionService) List(page, pageSize int) ([]models.RuleVersion, int64, error) {
	var ruleVersions []models.RuleVersion
	var total int64
	
	s.db.Model(&models.RuleVersion{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := s.db.Order("effective_from DESC").Offset(offset).Limit(pageSize).Find(&ruleVersions).Error
	
	return ruleVersions, total, err
}

func (s *RuleVersionService) Get(id uint) (*models.RuleVersion, error) {
	var ruleVersion models.RuleVersion
	err := s.db.First(&ruleVersion, id).Error
	return &ruleVersion, err
}

func (s *RuleVersionService) GetByRuleVersionNo(ruleVersionNo string) (*models.RuleVersion, error) {
	var ruleVersion models.RuleVersion
	err := s.db.Where("rule_version_no = ?", ruleVersionNo).First(&ruleVersion).Error
	return &ruleVersion, err
}

func (s *RuleVersionService) Create(ruleVersion *models.RuleVersion) error {
	return s.db.Create(ruleVersion).Error
}

func (s *RuleVersionService) Update(id uint, ruleVersion *models.RuleVersion) error {
	return s.db.Model(&models.RuleVersion{}).Where("id = ?", id).Updates(ruleVersion).Error
}

func (s *RuleVersionService) Delete(id uint) error {
	return s.db.Delete(&models.RuleVersion{}, id).Error
}

func (s *RuleVersionService) PreviewImpact(ruleVersionNo string, caseNo string) (map[string]interface{}, error) {
	ruleVersion, err := s.GetByRuleVersionNo(ruleVersionNo)
	if err != nil {
		return nil, err
	}
	
	var case_ models.DisputeCase
	if err := s.db.Where("case_no = ?", caseNo).First(&case_).Error; err != nil {
		return nil, err
	}
	
	return map[string]interface{}{
		"ruleVersion": ruleVersion,
		"case":        case_,
		"impact": map[string]interface{}{
			"protectionDays": ruleVersion.PartnerProtectionDays,
			"overrideDays":   ruleVersion.DirectOverrideDays,
		},
	}, nil
}
