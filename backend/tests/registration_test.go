package tests

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"testing"
)

func TestRegistrationService_Create(t *testing.T) {
	service := services.NewRegistrationService(testDB)
	testCase := createTestCase()
	
	registration := &models.Registration{
		RegNo:               "TEST_REG_001",
		CaseNo:              testCase.CaseNo,
		PartnerName:         "测试合作伙伴A",
		RegisteredAt:        time.Now(),
		ProtectionExpiresAt: time.Now().AddDate(0, 3, 0),
		ContactHashMatched:  true,
	}
	
	err := service.Create(registration)
	if err != nil {
		t.Errorf("Failed to create registration: %v", err)
	}
}

func TestRegistrationService_FreezeByCaseNo(t *testing.T) {
	service := services.NewRegistrationService(testDB)
	testCase := createTestCase()
	testReg := createTestRegistration(testCase.CaseNo)
	
	err := service.FreezeByCaseNo(testCase.CaseNo)
	if err != nil {
		t.Errorf("Failed to freeze registrations: %v", err)
	}
	
	var found models.Registration
	testDB.First(&found, testReg.ID)
	
	if !found.IsFrozen {
		t.Error("Registration should be frozen")
	}
}
