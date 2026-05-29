package tests

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"testing"
)

func TestRulingService_Confirm(t *testing.T) {
	evidenceService := services.NewEvidenceFreezeService(testDB)
	rulingService := services.NewRulingService(testDB, evidenceService)
	
	testCase := createTestCase()
	testRuleVersion := createTestRuleVersion()
	createTestRegistration(testCase.CaseNo)
	createTestInteraction(testCase.CaseNo)
	
	scoreService := services.NewScoreCalculationService(testDB)
	scoreExplanation, _ := scoreService.Calculate(testCase.CaseNo, testRuleVersion.RuleVersionNo)
	
	ruling := &models.Ruling{
		RulingNo:         "TEST_RUL_001",
		CaseNo:          testCase.CaseNo,
		OwnerType:       "合作伙伴",
		OwnerName:       "测试合作伙伴",
		ReasonNarrative: "测试裁定原因",
	}
	
	err := rulingService.Create(ruling)
	if err != nil {
		t.Errorf("Failed to create ruling: %v", err)
	}
	
	err = rulingService.Confirm(ruling.ID)
	if err != nil {
		t.Errorf("Failed to confirm ruling: %v", err)
	}
	
	var foundRuling models.Ruling
	testDB.First(&foundRuling, ruling.ID)
	
	if !foundRuling.IsConfirmed {
		t.Error("Ruling should be confirmed")
	}
	
	if foundRuling.FrozenScoreExplainNo == "" {
		t.Error("Frozen score explain no should not be empty")
	}
}

func TestRulingFreeze_Evidence(t *testing.T) {
	evidenceService := services.NewEvidenceFreezeService(testDB)
	
	testCase := createTestCase()
	testReg := createTestRegistration(testCase.CaseNo)
	testInt := createTestInteraction(testCase.CaseNo)
	
	tx := testDB.Begin()
	err := evidenceService.FreezeEvidence(tx, testCase.CaseNo)
	if err != nil {
		tx.Rollback()
		t.Errorf("Failed to freeze evidence: %v", err)
	}
	tx.Commit()
	
	var foundReg models.Registration
	testDB.First(&foundReg, testReg.ID)
	if !foundReg.IsFrozen {
		t.Error("Registration should be frozen")
	}
	
	var foundInt models.Interaction
	testDB.First(&foundInt, testInt.ID)
	if !foundInt.IsFrozen {
		t.Error("Interaction should be frozen")
	}
}

func TestRulingFreeze_Score(t *testing.T) {
	evidenceService := services.NewEvidenceFreezeService(testDB)
	
	testCase := createTestCase()
	testRuleVersion := createTestRuleVersion()
	createTestRegistration(testCase.CaseNo)
	createTestInteraction(testCase.CaseNo)
	
	scoreService := services.NewScoreCalculationService(testDB)
	scoreExplanation, _ := scoreService.Calculate(testCase.CaseNo, testRuleVersion.RuleVersionNo)
	
	tx := testDB.Begin()
	frozenScoreNo, err := evidenceService.FreezeScore(tx, testCase.CaseNo)
	if err != nil {
		tx.Rollback()
		t.Errorf("Failed to freeze score: %v", err)
	}
	tx.Commit()
	
	if frozenScoreNo == "" {
		t.Error("Frozen score no should not be empty")
	}
	
	var foundScore models.ScoreExplanation
	testDB.First(&foundScore, scoreExplanation.ID)
	if !foundScore.IsFrozen {
		t.Error("Score explanation should be frozen")
	}
}
