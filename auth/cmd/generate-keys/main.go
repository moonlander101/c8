package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"flag"
	"log"
	"os"
	"path/filepath"
)

func main() {
	dir := flag.String("dir", "./keys", "Directory to write the Ed25519 key pair into")
	force := flag.Bool("force", false, "Overwrite an existing private key")
	flag.Parse()

	privPath := filepath.Join(*dir, "ed25519_private.pem")
	if _, err := os.Stat(privPath); err == nil && !*force {
		log.Fatalf("refusing to overwrite existing private key at %s; re-run with -force to rotate", privPath)
	}

	if err := os.MkdirAll(*dir, 0o700); err != nil {
		log.Fatalf("create keys directory: %v", err)
	}

	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		log.Fatalf("generate ed25519 key pair: %v", err)
	}

	kid, err := randomHex(16)
	if err != nil {
		log.Fatalf("generate key id: %v", err)
	}

	privDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		log.Fatalf("marshal private key: %v", err)
	}

	pubDER, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		log.Fatalf("marshal public key: %v", err)
	}

	if err := writeKey(privPath, "PRIVATE KEY", privDER, 0o600); err != nil {
		log.Fatalf("write private key: %v", err)
	}
	if err := writeKey(filepath.Join(*dir, "ed25519_public.pem"), "PUBLIC KEY", pubDER, 0o644); err != nil {
		log.Fatalf("write public key: %v", err)
	}
	if err := os.WriteFile(filepath.Join(*dir, "ed25519_kid"), []byte(kid), 0o644); err != nil {
		log.Fatalf("write key id: %v", err)
	}

	abs, _ := filepath.Abs(*dir)
	log.Printf("Ed25519 key pair written to %s (kid: %s)", abs, kid)
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func writeKey(path, typ string, der []byte, mode os.FileMode) error {
	return os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der}), mode)
}
