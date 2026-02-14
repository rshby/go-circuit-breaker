package config

import (
	"fmt"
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

func MidtransEndpoint() string {
	return os.Getenv("MIDTRANS_ENDPOINT")
}

func MidtransBasicAuth() string {
	auth := fmt.Sprintf("Basic %s", os.Getenv("MIDTRANS_BASIC_AUTH"))
	return auth
}
