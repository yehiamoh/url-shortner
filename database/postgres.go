package database

import (
	"log"
	models "url-shortner/models/entites"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)




func ConnectToPostgres(url string)*gorm.DB{

	var err error

	DB,err :=gorm.Open(postgres.Open(url),&gorm.Config{})

	if err!=nil{
		log.Fatal("error in connecting to the database",err)
	}
	
	if err:=DB.AutoMigrate(&models.URL{});err!=nil{
		log.Fatal("Error in migrating the tables")
	}

	log.Println("Connected to PostgreSQL")
	return DB
}