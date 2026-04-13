package tokens

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
	"github.com/moonlander101/c8-auth/internal/domain"
)

type JWTProvider struct {
	secretKey string
}

func NewJWTProvider(secretKey string) *JWTProvider {
	return &JWTProvider{
		secretKey: secretKey,
	}
}

func (p *JWTProvider) GenerateToken(authToken domain.AuthToken) (string, error) {
	claims := jwt.MapClaims{}

	claims["sub"] = authToken.Subject
	claims["iat"] = authToken.CreatedAt
	claims["exp"] = authToken.ExpiresAt

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(p.secretKey))
	if err != nil {
		return "", err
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
		if errors.Is(err, jwt.ErrTokenExpired) {
			return domain.AuthToken{}, domain.ErrTokenExpired
		} else if errors.Is(err, jwt.ErrTokenMalformed) {
			return domain.AuthToken{}, domain.ErrInvalidToken
		} else {
			return domain.AuthToken{}, err
		}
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
