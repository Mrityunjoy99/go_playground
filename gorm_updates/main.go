package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// User struct with GORM tags matching the existing table structure
type User struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
	FirstName   string    `gorm:"column:first_name;not null" json:"first_name"`
	LastName    string    `gorm:"column:last_name;not null" json:"last_name"`
	Email       string    `gorm:"column:email;not null" json:"email"`
	Phone       string    `gorm:"column:phone;not null" json:"phone"`
	Age         *int      `gorm:"column:age" json:"age"`
	IsActive    bool      `gorm:"column:is_active" json:"is_active"`
	Description *string   `gorm:"column:description;type:text" json:"description"`
}

var db *gorm.DB

func initDB() {
	dsn := "host=localhost user=postgres password=postgres dbname=test_db port=5432 sslmode=disable"
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
}

func main() {
	initDB()

	var user User
	if err := db.Where("id = ?", "603d3fd0-31e9-43b9-a472-eb9373c2ad34").First(&user).Error; err != nil {
		log.Printf("No user found to update: %v", err)
		return
	}

	fmt.Printf("User found: %+v\n", user)

	user.IsActive = false

	fmt.Printf("Updating using gorm.Updates() by struct\n")
	result := db.Updates(&user)
	if result.Error != nil {
		log.Printf("Error updating user: %v", result.Error)
		return
	}

	userMap := make(map[string]interface{})

	userJson, err := json.Marshal(user)
	if err != nil {
		log.Printf("Error marshalling user: %v", err)
		return
	}

	err = json.Unmarshal(userJson, &userMap)
	if err != nil {
		log.Printf("Error unmarshalling user: %v", err)
		return
	}

	fmt.Printf("User map: %+v\n", userMap)
	result = db.Table("users").Where("id = ?", user.ID).Updates(userMap)
	if result.Error != nil {
		log.Printf("Error updating user: %v", result.Error)
		return
	}

	fmt.Printf("User updated successfully")
}
