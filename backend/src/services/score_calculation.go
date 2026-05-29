package services

import (
	"channel-dispute-workbench/src/models"
	"fmt"
	"gorm.io/gorm"
	"time"
)

type ScoreCalculationService struct {
	db *gorm.DB
}

func NewScoreCalculationService(db *gorm.DB) *ScoreCalculationService {
	return &ScoreCalculationService{db: db}
}

func (s *ScoreCalculationService) Calculate(caseNo string, ruleVersionNo string) (*models.ScoreExplanation, error) {
	var case_ models.DisputeCase
	if err := s.db.Where("case_no = ?", caseNo).First(&case_).Error; err != nil {
		return nil, err
	}
	
	var registrations []models.Registration
	s.db.Where("case_no = ?", caseNo).Find(&registrations)
	
	var interactions []models.Interaction
	s.db.Where("case_no = ?", caseNo).Find(&interactions)
	
	registrationScore := s.calculateRegistrationScore(registrations)
	interactionScore := s.calculateInteractionScore(interactions)
	territoryScore := s.calculateTerritoryScore(case_.Region)
	
	totalScore := (registrationScore + interactionScore + territoryScore) / 3
	
	penaltyReason := ""
	if !s.hasContactHashMatch(registrations) {
		penaltyReason = "联系人信息不匹配"
		totalScore -= 10
	}
	
	scoreExplainNo := fmt.Sprintf("SE%s", time.Now().Format("20060102150405"))
	
	scoreExplanation := &models.ScoreExplanation{
		ScoreExplainNo:    scoreExplainNo,
		CaseNo:           caseNo,
		RuleVersionNo:    ruleVersionNo,
		RegistrationScore: registrationScore,
		InteractionScore:  interactionScore,
		TerritoryScore:    territoryScore,
		TotalScore:        totalScore,
		PenaltyReason:     penaltyReason,
	}
	
	if err := s.db.Create(scoreExplanation).Error; err != nil {
		return nil, err
	}
	
	return scoreExplanation, nil
}

func (s *ScoreCalculationService) calculateRegistrationScore(registrations []models.Registration) float64 {
	if len(registrations) == 0 {
		return 0
	}
	
	score := 0.0
	for _, reg := range registrations {
		if reg.ContactHashMatched {
			score += 20
		}
		if reg.ProtectionExpiresAt.After(time.Now()) {
			score += 15
		}
	}
	
	return min(score, 100)
}

func (s *ScoreCalculationService) calculateInteractionScore(interactions []models.Interaction) float64 {
	if len(interactions) == 0 {
		return 0
	}
	
	score := 0.0
	gradeScores := map[string]float64{
		"A": 25,
		"B": 20,
		"C": 15,
		"D": 10,
	}
	
	for _, interaction := range interactions {
		if gradeScore, ok := gradeScores[interaction.EvidenceGrade]; ok {
			score += gradeScore
		}
	}
	
	return min(score, 100)
}

func (s *ScoreCalculationService) calculateTerritoryScore(region string) float64 {
	regionScores := map[string]float64{
		"CN-NORTH": 80,
		"CN-SOUTH": 75,
		"CN-EAST":  85,
		"CN-WEST":  70,
	}
	
	if score, ok := regionScores[region]; ok {
		return score
	}
	return 70
}

func (s *ScoreCalculationService) hasContactHashMatch(registrations []models.Registration) bool {
	for _, reg := range registrations {
		if reg.ContactHashMatched {
			return true
		}
	}
	return false
}

func (s *ScoreCalculationService) GetByCaseNo(caseNo string) (*models.ScoreExplanation, error) {
	var scoreExplanation models.ScoreExplanation
	err := s.db.Where("case_no = ?", caseNo).Order("created_at DESC").First(&scoreExplanation).Error
	return &scoreExplanation, err
}

func (s *ScoreCalculationService) Recalculate(caseNo string, ruleVersionNo string) (*models.ScoreExplanation, error) {
	return s.Calculate(caseNo, ruleVersionNo)
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
