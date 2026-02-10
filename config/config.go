package config

import (
	"go-circuit-breaker/utils/helper"
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

// LoadConfig reads and load value from env
func LoadConfig() {
	if err := godotenv.Load("./.env"); err != nil {
		logrus.Fatal(err)
	}
}

func AppPort() int {
	return helper.Number[int](os.Getenv("APP_PORT"))
}
