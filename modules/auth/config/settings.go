package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Settings struct {
	JWTSecret   string
	JWTDuration time.Duration
	SaltRounds  int
	Salt        string
}

func LoadFromEnv() Settings {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	duration := os.Getenv("JWT_DURATION")
	numDuration, err := strconv.Atoi(duration)
	if err != nil {
		panic(err)
	}

	return Settings{
		JWTSecret:   os.Getenv("JWT_SECRET"),
		JWTDuration: time.Duration(numDuration) * time.Minute,
	}
}
