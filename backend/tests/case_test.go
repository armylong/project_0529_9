package tests

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"testing"
)

func TestCaseService_Create(t *testing.T) {
	service := services.NewCaseService(testDB)
	
	case_ := &models.DisputeCase{
		CaseNo:       "TEST_CASE_001",
		LeadAlias:    "测试客户A",
		Region:       "CN-NORTH",
		ProductLine:  "企业服务",
		OpenedBy:     "张三",
		CurrentStage: "待评分",
	}
	
	err := service.Create(case_)
	if err != nil {
		t.Errorf("Failed to create case: %v", err)
	}
	
	if case_.ID == 0 {
		t.Error("Case ID should not be zero after creation")
	}
}

func TestCaseService_Get(t *testing.T) {
	service := services.NewCaseService(testDB)
	testCase := createTestCase()
	
	found, err := service.Get(testCase.ID)
	if err != nil {
		t.Errorf("Failed to get case: %v", err)
	}
	
	if found.CaseNo != testCase.CaseNo {
		t.Errorf("Expected case no %s, got %s", testCase.CaseNo, found.CaseNo)
	}
}

func TestCaseService_List(t *testing.T) {
	service := services.NewCaseService(testDB)
	
	for i := 0; i < 5; i++ {
		createTestCase()
	}
	
	cases, total, err := service.List(1, 10)
	if err != nil {
		t.Errorf("Failed to list cases: %v", err)
	}
	
	if total < 5 {
		t.Errorf("Expected at least 5 cases, got %d", total)
	}
	
	if len(cases) < 5 {
		t.Errorf("Expected at least 5 cases in list, got %d", len(cases))
	}
}

func TestCaseService_Update(t *testing.T) {
	service := services.NewCaseService(testDB)
	testCase := createTestCase()
	
	updates := &models.DisputeCase{
		CurrentStage: "待裁定",
	}
	
	err := service.Update(testCase.ID, updates)
	if err != nil {
		t.Errorf("Failed to update case: %v", err)
	}
	
	found, _ := service.Get(testCase.ID)
	if found.CurrentStage != "待裁定" {
		t.Errorf("Expected stage '待裁定', got '%s'", found.CurrentStage)
	}
}

func TestCaseService_Delete(t *testing.T) {
	service := services.NewCaseService(testDB)
	testCase := createTestCase()
	
	err := service.Delete(testCase.ID)
	if err != nil {
		t.Errorf("Failed to delete case: %v", err)
	}
	
	_, err = service.Get(testCase.ID)
	if err == nil {
		t.Error("Case should be deleted")
	}
}
