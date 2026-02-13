package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Settings struct {
	JWTSecret               string
	TokenTTL                time.Duration
	TicketTTL               time.Duration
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
	tokenDuration := os.Getenv("TOKEN_TTL_MINUTES")
	if tokenDuration == "" {
		panic("TOKEN_TTL_MINUTES is not set")
	}
	numDuration, err := strconv.Atoi(tokenDuration)
	if err != nil {
		panic(err)
	}

	ticketDuration := os.Getenv("TICKET_TTL_MINUTES")
	if ticketDuration == "" {
		panic("TICKET_TTL_MINUTES is not set")
	}
	numTicketDuration, err := strconv.Atoi(ticketDuration)
	if err != nil {
		panic(err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		panic("JWT_SECRET is not set")
	}

	return Settings{
		JWTSecret:               jwtSecret,
		TokenTTL:                time.Duration(numDuration) * time.Minute,
		TicketTTL:               time.Duration(numTicketDuration) * time.Minute,
		PasswordHashMemory:      64 * 1024,
		PasswordHashTime:        2,
		PasswordHashParallelism: 2,
		SaltLength:              16,
		KeyLength:               32,
	}
}
