package tests

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"testing"
	"time"
)

func TestRuleVersionService_Create(t *testing.T) {
	service := services.NewRuleVersionService(testDB)
	
	ruleVersion := &models.RuleVersion{
		RuleVersionNo:         "TEST_RV_001",
		Region:               "CN-NORTH",
		EffectiveFrom:        time.Now(),
		PartnerProtectionDays: 90,
		DirectOverrideDays:   30,
	}
	
	err := service.Create(ruleVersion)
	if err != nil {
		t.Errorf("Failed to create rule version: %v", err)
	}
}

func TestRuleVersionService_PreviewImpact(t *testing.T) {
	service := services.NewRuleVersionService(testDB)
	
	ruleVersion := createTestRuleVersion()
	testCase := createTestCase()
	
	impact, err := service.PreviewImpact(ruleVersion.RuleVersionNo, testCase.CaseNo)
	if err != nil {
		t.Errorf("Failed to preview impact: %v", err)
	}
	
	if impact["ruleVersion"] == nil {
		t.Error("Impact should include rule version")
	}
	
	if impact["case"] == nil {
		t.Error("Impact should include case")
	}
}

func TestRuleVersionService_List(t *testing.T) {
	service := services.NewRuleVersionService(testDB)
	
	for i := 0; i < 3; i++ {
		createTestRuleVersion()
	}
	
	ruleVersions, total, err := service.List(1, 10)
	if err != nil {
		t.Errorf("Failed to list rule versions: %v", err)
	}
	
	if total < 3 {
		t.Errorf("Expected at least 3 rule versions, got %d", total)
	}
}
