package postgres

import (
	"cafe/config"
	"cafe/internal/model"
	"log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(cfg config.DatabaseConfig) {
	dsn := cfg.Dsn
	var err error
	if DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{}); err != nil {
		log.Print("failed to connect to database, error:", err)
	}

}

func AutoMigrate() {
	err := DB.AutoMigrate(&model.Product{}, &model.Feedback{}, &model.Admins{})
	if err != nil {
		log.Println("failed to automigrate, error:", err)
	}

}

func GetDB() *gorm.DB {
	return DB
}
