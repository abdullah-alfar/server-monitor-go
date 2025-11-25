package database

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() error {
	dsn := "root:root@tcp(127.0.0.1:3306)/testdb?parseTime=true&charset=utf8mb4"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	DB = db

	log.Println("DB connected!", db)

	log.Println("✅ تم الاتصال بقاعدة البيانات بنجاح")
	return nil
}
