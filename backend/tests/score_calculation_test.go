package tests

import (
	"channel-dispute-workbench/src/services"
	"testing"
)

func TestScoreCalculationService_Calculate(t *testing.T) {
	service := services.NewScoreCalculationService(testDB)
	
	testCase := createTestCase()
	testRuleVersion := createTestRuleVersion()
	createTestRegistration(testCase.CaseNo)
	createTestInteraction(testCase.CaseNo)
	
	scoreExplanation, err := service.Calculate(testCase.CaseNo, testRuleVersion.RuleVersionNo)
	if err != nil {
		t.Errorf("Failed to calculate score: %v", err)
	}
	
	if scoreExplanation.TotalScore == 0 {
		t.Error("Total score should not be zero")
	}
	
	if scoreExplanation.CaseNo != testCase.CaseNo {
		t.Errorf("Expected case no %s, got %s", testCase.CaseNo, scoreExplanation.CaseNo)
	}
}

func TestScoreCalculationService_GetByCaseNo(t *testing.T) {
	service := services.NewScoreCalculationService(testDB)
	
	testCase := createTestCase()
	testRuleVersion := createTestRuleVersion()
	createTestRegistration(testCase.CaseNo)
	createTestInteraction(testCase.CaseNo)
	
	_, err := service.Calculate(testCase.CaseNo, testRuleVersion.RuleVersionNo)
	if err != nil {
		t.Errorf("Failed to calculate score: %v", err)
	}
	
	scoreExplanation, err := service.GetByCaseNo(testCase.CaseNo)
	if err != nil {
		t.Errorf("Failed to get score explanation: %v", err)
	}
	
	if scoreExplanation.CaseNo != testCase.CaseNo {
		t.Errorf("Expected case no %s, got %s", testCase.CaseNo, scoreExplanation.CaseNo)
	}
}

func TestScoreCalculationService_Recalculate(t *testing.T) {
	service := services.NewScoreCalculationService(testDB)
	
	testCase := createTestCase()
	testRuleVersion := createTestRuleVersion()
	createTestRegistration(testCase.CaseNo)
	createTestInteraction(testCase.CaseNo)
	
	scoreExplanation, err := service.Recalculate(testCase.CaseNo, testRuleVersion.RuleVersionNo)
	if err != nil {
		t.Errorf("Failed to recalculate score: %v", err)
	}
	
	if scoreExplanation.TotalScore == 0 {
		t.Error("Total score should not be zero after recalculation")
	}
}
