package tokens

import (
	"crypto/ed25519"
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/moonlander101/c8-auth/internal/domain"
)

type JWTProvider struct {
	secretKey string
	keyPair   KeyPair
}

type KeyPair struct {
	privateKey ed25519.PrivateKey
	publicKey  ed25519.PublicKey
	keyID      string
}

func NewJWTProvider(secretKey string, privateKey ed25519.PrivateKey, publicKey ed25519.PublicKey, keyID string) *JWTProvider {
	return &JWTProvider{
		secretKey: secretKey,
		keyPair: KeyPair{
			privateKey: privateKey,
			publicKey:  publicKey,
			keyID:      keyID,
		},
	}
}

func (p *JWTProvider) PublicKey() (ed25519.PublicKey, string) {
	return p.keyPair.publicKey, p.keyPair.keyID
}

func (p *JWTProvider) GenerateToken(authToken domain.AuthToken) (string, error) {
	claims := jwt.MapClaims{}

	claims["sub"] = authToken.Subject
	claims["typ"] = domain.TokenTypeUser
	claims["iat"] = authToken.CreatedAt
	claims["exp"] = authToken.ExpiresAt

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(p.secretKey))
	if err != nil {
		return "", fmt.Errorf("%w: %w", domain.ErrInternal, err)
	}

	return tokenString, nil
}

func (p *JWTProvider) GenerateServiceAccountToken(saToken domain.ServiceAccountToken) (string, error) {
	claims := jwt.MapClaims{}

	claims["sub"] = saToken.Subject
	claims["iat"] = saToken.CreatedAt
	claims["exp"] = saToken.ExpiresAt

	claims["typ"] = domain.TokenTypeServiceAccount
	claims["scopes"] = saToken.Scopes

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	token.Header["kid"] = p.keyPair.keyID

	tokenString, err := token.SignedString(p.keyPair.privateKey)
	if err != nil {
		return "", fmt.Errorf("%w: %w", domain.ErrInternal, err)
	}

	return tokenString, nil
}

func (p *JWTProvider) ValidateToken(tokenString string) (domain.AuthToken, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, domain.ErrUnexpectedSigning
		}
		return []byte(p.secretKey), nil
	})

	if err != nil {
		return domain.AuthToken{}, classifyTokenError(err)
	}

	if !token.Valid {
		return domain.AuthToken{}, domain.ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return domain.AuthToken{}, domain.ErrInvalidClaims
	}

	authToken := domain.AuthToken{}

	for key, value := range claims {
		switch key {
		case "sub":
			if val, ok := value.(string); ok {
				authToken.Subject = val
			}
		case "type":
			if val, ok := value.(string); ok {
				authToken.Type = val
			}
		case "iat":
			if val, ok := value.(float64); ok {
				authToken.CreatedAt = int64(val)
			}
		case "exp":
			if val, ok := value.(float64); ok {
				authToken.ExpiresAt = int64(val)
			}
		}
	}

	return authToken, nil
}

func (p *JWTProvider) ValidateServiceAccountToken(tokenString string) (domain.ServiceAccountToken, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodEd25519); !ok {
			return nil, domain.ErrUnexpectedSigning
		}
		return p.keyPair.publicKey, nil
	})

	if err != nil {
		return domain.ServiceAccountToken{}, classifyTokenError(err)
	}

	if !token.Valid {
		return domain.ServiceAccountToken{}, domain.ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return domain.ServiceAccountToken{}, domain.ErrInvalidClaims
	}

	saToken := domain.ServiceAccountToken{}

	for key, value := range claims {
		switch key {
		case "sub":
			if val, ok := value.(string); ok {
				saToken.Subject = val
			}
		case "type":
			if val, ok := value.(string); ok {
				saToken.Type = val
			}
		case "iat":
			if val, ok := value.(float64); ok {
				saToken.CreatedAt = int64(val)
			}
		case "exp":
			if val, ok := value.(float64); ok {
				saToken.ExpiresAt = int64(val)
			}
		case "scopes":
			if val, ok := value.([]interface{}); ok {
				scopes := make([]string, len(val))
				for i, v := range val {
					if s, ok := v.(string); ok {
						scopes[i] = s
					}
				}
				saToken.Scopes = scopes
			}
		}
	}

	return saToken, nil
}

func classifyTokenError(err error) error {
	sentinel := domain.ErrInvalidToken
	switch {
	case errors.Is(err, domain.ErrUnexpectedSigning):
		sentinel = domain.ErrUnexpectedSigning
	case errors.Is(err, jwt.ErrTokenSignatureInvalid):
		// An untrusted signature takes precedence over expiry claims.
	case errors.Is(err, jwt.ErrTokenExpired):
		sentinel = domain.ErrTokenExpired
	case errors.Is(err, jwt.ErrTokenInvalidClaims):
		sentinel = domain.ErrInvalidClaims
	}
	return fmt.Errorf("%w: %w", sentinel, err)
}
