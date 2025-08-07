package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Database struct {
	Driver   string
	Name     string
	Host     string
	User     string
	Password string
	Port     string
}
type Server struct {
	ServerPort   string
	JWTSecretKey string
}
type Config struct {
	Server
	Database
}

func LoadConf() *Config {
	_ = godotenv.Load(".env")
	return &Config{
		Database: Database{
			Name:     os.Getenv("DB_NAME"),
			Host:     os.Getenv("DB_HOST"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Port:     os.Getenv("DB_PORT"),
			Driver:   os.Getenv("DRIVER"),
		},
		Server: Server{
			ServerPort:   os.Getenv("SERVER_PORT"),
			JWTSecretKey: os.Getenv("JWT_SECRET_KEY"),
		},
	}
}
