package db

import (
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Design struct {
	gorm.Model
	ID          string `gorm:"primaryKey;type:varchar(255)"`
	Name        string `gorm:"type:varchar(255)"`
	Description string `gorm:"type:text"`
	Status      string `gorm:"type:varchar(50)"`
	Namespace   string `gorm:"type:varchar(255)"`
}

func GetDBSession() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	return db, nil
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&Design{})
}
