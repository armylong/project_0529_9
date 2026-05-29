package tests

import (
	"channel-dispute-workbench/src/config"
	"channel-dispute-workbench/src/database"
	"channel-dispute-workbench/src/models"
	"gorm.io/gorm"
	"log"
	"os"
	"testing"
	"time"
)

var testDB *gorm.DB

func TestMain(m *testing.M) {
	setupTestDatabase()
	code := m.Run()
	cleanupTestDatabase()
	os.Exit(code)
}

func setupTestDatabase() {
	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBUser:     "postgres",
		DBPassword: "postgres",
		DBName:     "channel_dispute_test",
	}
	
	var err error
	testDB, err = database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to test database: %v", err)
	}
	
	if err := database.Migrate(testDB); err != nil {
		log.Fatalf("Failed to migrate test database: %v", err)
	}
}

func cleanupTestDatabase() {
	testDB.Exec("DROP TABLE IF EXISTS evidence_tasks, rulings, score_explanations, interactions, registrations, dispute_cases, rule_versions CASCADE")
}

func createTestCase() *models.DisputeCase {
	case_ := &models.DisputeCase{
		CaseNo:       "TEST001",
		LeadAlias:    "测试客户",
		Region:       "CN-NORTH",
		ProductLine:  "测试产品线",
		OpenedBy:     "测试人员",
		CurrentStage: "待评分",
	}
	testDB.Create(case_)
	return case_
}

func createTestRuleVersion() *models.RuleVersion {
	ruleVersion := &models.RuleVersion{
		RuleVersionNo:         "TEST_RV001",
		Region:               "CN-NORTH",
		EffectiveFrom:        time.Now(),
		PartnerProtectionDays: 90,
		DirectOverrideDays:   30,
	}
	testDB.Create(ruleVersion)
	return ruleVersion
}

func createTestRegistration(caseNo string) *models.Registration {
	registration := &models.Registration{
		RegNo:               "TEST_REG001",
		CaseNo:              caseNo,
		PartnerName:         "测试合作伙伴",
		RegisteredAt:        time.Now(),
		ProtectionExpiresAt: time.Now().AddDate(0, 3, 0),
		ContactHashMatched:  true,
	}
	testDB.Create(registration)
	return registration
}

func createTestInteraction(caseNo string) *models.Interaction {
	interaction := &models.Interaction{
		InteractionNo: "TEST_INT001",
		CaseNo:        caseNo,
		ActorName:     "测试参与者",
		ActorOrgType:  "合作伙伴",
		OccurredAt:    time.Now(),
		Channel:       "电话",
		EvidenceGrade: "A",
	}
	testDB.Create(interaction)
	return interaction
}
