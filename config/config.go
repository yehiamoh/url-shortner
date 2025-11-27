package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)
type Config struct {
	PostgreSQLURL string
	RedisURL      string
}

func LoadConfigs() *Config {
	err:=godotenv.Load()
	if err!=nil{
		log.Println("Error in Loading Configs",err.Error())
	}

	
	pgUser:=os.Getenv("DB_USER")
	pgPassword:=os.Getenv("DB_PASSWORD")
	pgHost := os.Getenv("DB_HOST")
	pgPort := os.Getenv("DB_PORT")
	pgName:=os.Getenv("DB_Name")

	
	redisHost:=os.Getenv("REDIS_HOST")
	redisPort:=os.Getenv("REDIS_PORT")


	pgURL:=fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",pgUser,pgPassword,pgHost,pgPort,pgName)

	redisURL:=fmt.Sprintf("%s:%s",redisHost,redisPort)


	return &Config{
		PostgreSQLURL: pgURL,
		RedisURL: redisURL,
	}


}