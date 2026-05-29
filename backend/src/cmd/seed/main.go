package main

import (
	"log"
	"time"
	"channel-dispute-workbench/src/config"
	"channel-dispute-workbench/src/database"
	"channel-dispute-workbench/src/models"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	
	seedDatabase(db)
	log.Println("Database seeded successfully")
}

func seedDatabase(db *gorm.DB) {
	now := time.Now()
	
	ruleVersions := []models.RuleVersion{
		{
			RuleVersionNo:        "RV001",
			Region:              "CN-NORTH",
			EffectiveFrom:       now.AddDate(-1, 0, 0),
			PartnerProtectionDays: 90,
			DirectOverrideDays:   30,
		},
		{
			RuleVersionNo:        "RV002",
			Region:              "CN-SOUTH",
			EffectiveFrom:       now.AddDate(-1, 0, 0),
			PartnerProtectionDays: 60,
			DirectOverrideDays:   15,
		},
		{
			RuleVersionNo:        "RV003",
			Region:              "CN-EAST",
			EffectiveFrom:       now.AddDate(0, -6, 0),
			PartnerProtectionDays: 120,
			DirectOverrideDays:   45,
		},
	}
	
	for _, rv := range ruleVersions {
		db.FirstOrCreate(&rv, models.RuleVersion{RuleVersionNo: rv.RuleVersionNo})
	}
	
	cases := []models.DisputeCase{
		{
			CaseNo:       "CASE001",
			LeadAlias:    "客户A",
			Region:       "CN-NORTH",
			ProductLine:  "企业服务",
			OpenedBy:     "张三",
			CurrentStage: "待评分",
		},
		{
			CaseNo:       "CASE002",
			LeadAlias:    "客户B",
			Region:       "CN-SOUTH",
			ProductLine:  "云服务",
			OpenedBy:     "李四",
			CurrentStage: "待裁定",
		},
		{
			CaseNo:       "CASE003",
			LeadAlias:    "客户C",
			Region:       "CN-EAST",
			ProductLine:  "数据服务",
			OpenedBy:     "王五",
			CurrentStage: "已裁定",
		},
	}
	
	for _, c := range cases {
		db.FirstOrCreate(&c, models.DisputeCase{CaseNo: c.CaseNo})
	}
	
	registrations := []models.Registration{
		{
			RegNo:               "REG001",
			CaseNo:              "CASE001",
			PartnerName:         "合作伙伴A",
			RegisteredAt:        now.AddDate(0, -3, 0),
			ProtectionExpiresAt: now.AddDate(0, 0, 30),
			ContactHashMatched:  true,
		},
		{
			RegNo:               "REG002",
			CaseNo:              "CASE001",
			PartnerName:         "合作伙伴B",
			RegisteredAt:        now.AddDate(0, -2, 0),
			ProtectionExpiresAt: now.AddDate(0, 1, 0),
			ContactHashMatched:  true,
		},
		{
			RegNo:               "REG003",
			CaseNo:              "CASE002",
			PartnerName:         "合作伙伴C",
			RegisteredAt:        now.AddDate(0, -4, 0),
			ProtectionExpiresAt: now.AddDate(0, 0, 15),
			ContactHashMatched:  false,
		},
	}
	
	for _, r := range registrations {
		db.FirstOrCreate(&r, models.Registration{RegNo: r.RegNo})
	}
	
	interactions := []models.Interaction{
		{
			InteractionNo: "INT001",
			CaseNo:        "CASE001",
			ActorName:     "销售A",
			ActorOrgType:  "合作伙伴A",
			OccurredAt:    now.AddDate(0, -2, 0),
			Channel:       "电话",
			EvidenceGrade: "A",
		},
		{
			InteractionNo: "INT002",
			CaseNo:        "CASE001",
			ActorName:     "销售B",
			ActorOrgType:  "合作伙伴B",
			OccurredAt:    now.AddDate(0, -1, 0),
			Channel:       "邮件",
			EvidenceGrade: "B",
		},
		{
			InteractionNo: "INT003",
			CaseNo:        "CASE002",
			ActorName:     "销售C",
			ActorOrgType:  "合作伙伴C",
			OccurredAt:    now.AddDate(0, -3, 0),
			Channel:       "会议",
			EvidenceGrade: "A",
		},
	}
	
	for _, i := range interactions {
		db.FirstOrCreate(&i, models.Interaction{InteractionNo: i.InteractionNo})
	}
	
	scoreExplanations := []models.ScoreExplanation{
		{
			ScoreExplainNo:   "SE001",
			CaseNo:          "CASE001",
			RuleVersionNo:   "RV001",
			RegistrationScore: 85,
			InteractionScore:  90,
			TerritoryScore:    75,
			TotalScore:        83,
			PenaltyReason:     "",
		},
		{
			ScoreExplainNo:   "SE002",
			CaseNo:          "CASE002",
			RuleVersionNo:   "RV002",
			RegistrationScore: 70,
			InteractionScore:  80,
			TerritoryScore:    85,
			TotalScore:        78,
			PenaltyReason:     "联系人信息不匹配",
		},
	}
	
	for _, se := range scoreExplanations {
		db.FirstOrCreate(&se, models.ScoreExplanation{ScoreExplainNo: se.ScoreExplainNo})
	}
	
	rulings := []models.Ruling{
		{
			RulingNo:             "RUL001",
			CaseNo:              "CASE003",
			OwnerType:           "合作伙伴",
			OwnerName:           "合作伙伴D",
			ReasonNarrative:     "基于报备时间优先和证据质量综合评定",
			FrozenScoreExplainNo: "SE003",
		},
	}
	
	for _, r := range rulings {
		db.FirstOrCreate(&r, models.Ruling{RulingNo: r.RulingNo})
	}
	
	log.Println("Seed data created successfully")
}
