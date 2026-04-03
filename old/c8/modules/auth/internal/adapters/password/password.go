package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Params struct {
	Memory      uint32 // KiB
	Time        uint32 // iterations
	Parallelism uint8  // threads
	SaltLength  uint32 // bytes
	KeyLength   uint32 // bytes (hash length)
}

var DefaultParams = Params{
	Memory:      64 * 1024, // 64 MiB
	Time:        3,
	Parallelism: 2,
	SaltLength:  16,
	KeyLength:   32,
}

type PasswordProvider struct {
	params Params
}

func (pp PasswordProvider) HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password must not be empty")
	}

	salt := make([]byte, pp.params.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("read salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		pp.params.Time,
		pp.params.Memory,
		pp.params.Parallelism,
		pp.params.KeyLength,
	)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encoded := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, pp.params.Memory, pp.params.Time, pp.params.Parallelism, b64Salt, b64Hash,
	)

	return encoded, nil
}

func (pp PasswordProvider) VerifyPassword(password, encodedHash string) (bool, error) {
	p, salt, hash, err := pp.decodeHash(encodedHash)
	if err != nil {
		return false, err
	}

	otherHash := argon2.IDKey(
		[]byte(password),
		salt,
		p.Time,
		p.Memory,
		p.Parallelism,
		uint32(len(hash)),
	)

	// Constant-time compare
	if subtle.ConstantTimeCompare(hash, otherHash) == 1 {
		return true, nil
	}
	return false, nil
}

func (pp PasswordProvider) decodeHash(encoded string) (Params, []byte, []byte, error) {
	var p Params

	parts := strings.Split(encoded, "$")
	// parts: ["", "argon2id", "v=19", "m=...,t=...,p=...", "<salt>", "<hash>"]
	if len(parts) != 6 {
		return p, nil, nil, errors.New("invalid hash format")
	}
	if parts[1] != "argon2id" {
		return p, nil, nil, errors.New("unsupported algorithm")
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return p, nil, nil, errors.New("invalid version field")
	}
	if version != argon2.Version {
		return p, nil, nil, errors.New("incompatible argon2 version")
	}

	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Time, &p.Parallelism)
	if err != nil {
		return p, nil, nil, errors.New("invalid params field")
	}
	p.SaltLength = 16 // not stored explicitly in this format
	p.KeyLength = 32  // not stored explicitly in this format

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return p, nil, nil, errors.New("invalid salt encoding")
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return p, nil, nil, errors.New("invalid hash encoding")
	}

	return p, salt, hash, nil
}

func NewPasswordProvider(params Params) *PasswordProvider {
	return &PasswordProvider{
		params: params,
	}
}
