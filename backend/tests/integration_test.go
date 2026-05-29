package tests

import (
	"channel-dispute-workbench/src/handlers"
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	
	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	caseService := services.NewCaseService(testDB)
	caseHandler := handlers.NewCaseHandler(caseService)
	
	api := router.Group("/api/v1")
	{
		api.GET("/cases", caseHandler.List)
		api.GET("/cases/:id", caseHandler.Get)
		api.POST("/cases", caseHandler.Create)
		api.PUT("/cases/:id", caseHandler.Update)
		api.DELETE("/cases/:id", caseHandler.Delete)
	}
	
	return router
}

func TestIntegration_CaseAPI(t *testing.T) {
	router := setupRouter()
	
	t.Run("Create Case", func(t *testing.T) {
		case_ := models.DisputeCase{
			CaseNo:       "INTEGRATION_001",
			LeadAlias:    "集成测试客户",
			Region:       "CN-NORTH",
			ProductLine:  "集成测试产品",
			OpenedBy:     "集成测试人员",
			CurrentStage: "待评分",
		}
		
		jsonData, _ := json.Marshal(case_)
		req, _ := http.NewRequest("POST", "/api/v1/cases", bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")
		
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		
		if w.Code != 201 {
			t.Errorf("Expected status code 201, got %d", w.Code)
		}
	})
	
	t.Run("List Cases", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/cases", nil)
		
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		
		if w.Code != 200 {
			t.Errorf("Expected status code 200, got %d", w.Code)
		}
	})
}

func TestIntegration_RuleVersionSwitch(t *testing.T) {
	testCase := createTestCase()
	ruleVersion1 := createTestRuleVersion()
	ruleVersion2 := &models.RuleVersion{
		RuleVersionNo:         "TEST_RV002",
		Region:               "CN-NORTH",
		EffectiveFrom:        time.Now().AddDate(0, 1, 0),
		PartnerProtectionDays: 120,
		DirectOverrideDays:   45,
	}
	testDB.Create(ruleVersion2)
	
	createTestRegistration(testCase.CaseNo)
	createTestInteraction(testCase.CaseNo)
	
	scoreService := services.NewScoreCalculationService(testDB)
	
	score1, err := scoreService.Calculate(testCase.CaseNo, ruleVersion1.RuleVersionNo)
	if err != nil {
		t.Errorf("Failed to calculate score with rule version 1: %v", err)
	}
	
	score2, err := scoreService.Calculate(testCase.CaseNo, ruleVersion2.RuleVersionNo)
	if err != nil {
		t.Errorf("Failed to calculate score with rule version 2: %v", err)
	}
	
	if score1.RuleVersionNo == score2.RuleVersionNo {
		t.Error("Scores should have different rule versions")
	}
}

func TestIntegration_RulingConfirmFreeze(t *testing.T) {
	testCase := createTestCase()
	testRuleVersion := createTestRuleVersion()
	createTestRegistration(testCase.CaseNo)
	createTestInteraction(testCase.CaseNo)
	
	scoreService := services.NewScoreCalculationService(testDB)
	scoreService.Calculate(testCase.CaseNo, testRuleVersion.RuleVersionNo)
	
	evidenceService := services.NewEvidenceFreezeService(testDB)
	rulingService := services.NewRulingService(testDB, evidenceService)
	
	ruling := &models.Ruling{
		RulingNo:         "INTEGRATION_RUL_001",
		CaseNo:          testCase.CaseNo,
		OwnerType:       "合作伙伴",
		OwnerName:       "集成测试合作伙伴",
		ReasonNarrative: "集成测试裁定",
	}
	
	rulingService.Create(ruling)
	
	err := rulingService.Confirm(ruling.ID)
	if err != nil {
		t.Errorf("Failed to confirm ruling: %v", err)
	}
	
	var foundRuling models.Ruling
	testDB.First(&foundRuling, ruling.ID)
	
	if !foundRuling.IsConfirmed {
		t.Error("Ruling should be confirmed")
	}
	
	var registrations []models.Registration
	testDB.Where("case_no = ?", testCase.CaseNo).Find(&registrations)
	
	for _, reg := range registrations {
		if !reg.IsFrozen {
			t.Error("All registrations should be frozen after ruling confirmation")
		}
	}
	
	var interactions []models.Interaction
	testDB.Where("case_no = ?", testCase.CaseNo).Find(&interactions)
	
	for _, int_ := range interactions {
		if !int_.IsFrozen {
			t.Error("All interactions should be frozen after ruling confirmation")
		}
	}
}
