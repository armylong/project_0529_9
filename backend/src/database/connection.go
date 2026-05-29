package database

import (
	"fmt"
	"channel-dispute-workbench/src/config"
	"channel-dispute-workbench/src/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)
	
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}
	
	return db, nil
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.DisputeCase{},
		&models.Registration{},
		&models.Interaction{},
		&models.RuleVersion{},
		&models.ScoreExplanation{},
		&models.Ruling{},
		&models.EvidenceTask{},
	)
}
