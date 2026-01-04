package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Settings struct {
	JWTSecret               string
	JWTDuration             time.Duration
	PasswordHashMemory      uint32
	PasswordHashTime        uint32
	PasswordHashParallelism uint8
	SaltLength              uint32
	KeyLength               uint32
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
		JWTSecret:               os.Getenv("JWT_SECRET"),
		JWTDuration:             time.Duration(numDuration) * time.Minute,
		PasswordHashMemory:      64 * 1024,
		PasswordHashTime:        2,
		PasswordHashParallelism: 2,
		SaltLength:              16,
		KeyLength:               32,
	}
}
