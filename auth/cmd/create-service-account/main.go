package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"log"
	"log/slog"

	"github.com/joho/godotenv"
	"github.com/moonlander101/c8-auth/internal/adapters"
	"github.com/moonlander101/c8-auth/internal/adapters/db/mongo"
	"github.com/moonlander101/c8-auth/internal/domain"
)

func GenerateClientID() (string, error) {
	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return "sa_" + hex.EncodeToString(b), nil
}

func GenerateSecret() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func main() {
	name := flag.String("name", "", "Service name (required)")
	scopes := flag.String("scopes", "", "Comma-separated list of scopes (optional)")
	flag.Parse()

	if *name == "" {
		log.Fatal("Error: --name flag is required")
		return
	}

	var scopesSlice []string
	if *scopes != "" {
		scopesSlice = parseScopes(*scopes)
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
		return
	}

	client, err := mongo.NewClient(slog.Default())
	if err != nil {
		log.Fatal("Error creating MongoDB client: ", err)
		return
	}

	repo := mongo.NewRepository(client)
	hasher := adapters.NewPasswordHasher(adapters.DefaultParams)

	secretVal, err := GenerateSecret()
	if err != nil {
		log.Fatal("Error generating secret: ", err)
		return
	}

	clientID, err := GenerateClientID()
	if err != nil {
		log.Fatal("Error generating client ID: ", err)
		return
	}

	secret, err := hasher.Hash(secretVal)
	if err != nil {
		log.Fatal("Error hashing secret: ", err)
		return
	}

	err = repo.CreateServiceAccount(context.Background(), &domain.ServiceAccount{
		ID:     clientID,
		Secret: secret,
		Name:   *name,
		Scopes: scopesSlice,
	})

	if err != nil {
		log.Fatal("Error creating service account: ", err)
		return
	}

	log.Printf("Service account created successfully!\nClient ID: %s\nSecret: %s\nName: %s\nScopes: %v\n", clientID, secretVal, *name, scopesSlice)
	log.Println("WARNING - Store the secret securely. It will not be shown again.")
}

func parseScopes(scopes string) []string {
	if scopes == "" {
		return nil
	}
	var result []string
	for _, s := range splitComma(scopes) {
		if s != "" {
			result = append(result, s)
		}
	}
	return result
}

func splitComma(s string) []string {
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			result = append(result, s[start:i])
			start = i + 1
		}
	}
	result = append(result, s[start:])
	return result
}
