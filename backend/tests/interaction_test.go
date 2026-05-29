package tests

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"testing"
)

func TestInteractionService_Create(t *testing.T) {
	service := services.NewInteractionService(testDB)
	testCase := createTestCase()
	
	interaction := &models.Interaction{
		InteractionNo: "TEST_INT_001",
		CaseNo:        testCase.CaseNo,
		ActorName:     "测试参与者A",
		ActorOrgType:  "合作伙伴",
		OccurredAt:    time.Now(),
		Channel:       "电话",
		EvidenceGrade: "A",
	}
	
	err := service.Create(interaction)
	if err != nil {
		t.Errorf("Failed to create interaction: %v", err)
	}
}

func TestInteractionService_FreezeByCaseNo(t *testing.T) {
	service := services.NewInteractionService(testDB)
	testCase := createTestCase()
	testInt := createTestInteraction(testCase.CaseNo)
	
	err := service.FreezeByCaseNo(testCase.CaseNo)
	if err != nil {
		t.Errorf("Failed to freeze interactions: %v", err)
	}
	
	var found models.Interaction
	testDB.First(&found, testInt.ID)
	
	if !found.IsFrozen {
		t.Error("Interaction should be frozen")
	}
}
