package adapters

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/moonlander101/c8-auth/internal/domain"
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

type PasswordHasher struct {
	params Params
}

func NewPasswordHasher(params Params) *PasswordHasher {
	return &PasswordHasher{
		params: params,
	}
}

func (ph *PasswordHasher) Hash(password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("%w: password must not be empty", domain.ErrInvalidInput)
	}

	salt := make([]byte, ph.params.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("%w: read salt: %w", domain.ErrInternal, err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		ph.params.Time,
		ph.params.Memory,
		ph.params.Parallelism,
		ph.params.KeyLength,
	)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encoded := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, ph.params.Memory, ph.params.Time, ph.params.Parallelism, b64Salt, b64Hash,
	)

	return encoded, nil
}

func (ph *PasswordHasher) Compare(hash, password string) bool {
	p, salt, hashBytes, err := ph.decodeHash(hash)
	if err != nil {
		return false
	}

	otherHash := argon2.IDKey(
		[]byte(password),
		salt,
		p.Time,
		p.Memory,
		p.Parallelism,
		uint32(len(hashBytes)),
	)

	return subtle.ConstantTimeCompare(hashBytes, otherHash) == 1
}

func (ph *PasswordHasher) decodeHash(encoded string) (Params, []byte, []byte, error) {
	var p Params

	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		return p, nil, nil, fmt.Errorf("invalid hash format")
	}
	if parts[1] != "argon2id" {
		return p, nil, nil, fmt.Errorf("unsupported algorithm")
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return p, nil, nil, fmt.Errorf("invalid version field")
	}
	if version != argon2.Version {
		return p, nil, nil, fmt.Errorf("incompatible argon2 version")
	}

	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Time, &p.Parallelism)
	if err != nil {
		return p, nil, nil, fmt.Errorf("invalid params field")
	}
	p.SaltLength = 16
	p.KeyLength = 32

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return p, nil, nil, fmt.Errorf("invalid salt encoding")
	}

	hashBytes, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return p, nil, nil, fmt.Errorf("invalid hash encoding")
	}

	return p, salt, hashBytes, nil
}
