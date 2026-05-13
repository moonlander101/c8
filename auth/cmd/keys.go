package main

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
)

func loadKeyPair() (ed25519.PrivateKey, string, error) {
	absPath, err := filepath.Abs("./keys")
	if err != nil {
		return nil, "", fmt.Errorf("resolve keys directory: %w", err)
	}
	privPEM, err := os.ReadFile(filepath.Join(absPath, "ed25519_private.pem"))
	if err != nil {
		return nil, "", fmt.Errorf("read private key: %w", err)
	}

	block, _ := pem.Decode(privPEM)
	if block == nil {
		return nil, "", fmt.Errorf("decode private key pem")
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, "", fmt.Errorf("parse private key: %w", err)
	}
	privKey, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, "", fmt.Errorf("not an Ed25519 private key")
	}

	kid, err := os.ReadFile(filepath.Join("./keys", "ed25519_kid"))
	if err != nil {
		return nil, "", fmt.Errorf("read kid: %w", err)
	}

	return privKey, string(kid), nil
}
