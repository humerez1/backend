package database

import (
	"fmt"
	"os"
	"templates/models"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	godotenv.Load()
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dsn := "host=" + dbHost + " user=" + dbUser + " password=" + dbPassword + " dbname=" + dbName + " port=" + dbPort + " sslmode=disable"
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("Could not connect to database: %v", err))
	}
	DB = database
	database.AutoMigrate(models.User{}, models.Permission{}, models.Role{}, models.Template{}, models.Widget{}, models.Component{}, models.Dimension{}, models.Image{}, models.UserApiKey{}, models.ActivityLog{}, models.Category{})
}
