package token_provider

import (
	"c8/modules/auth/internal/domain"
	"c8/modules/auth/ports"
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTProvider struct {
	secretKey string
	issuer    string
	ttl       time.Duration
}

type jwtClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

func NewJWTProvider(secretKey, issuer string, ttl time.Duration) *JWTProvider {
	return &JWTProvider{
		secretKey: secretKey,
		issuer:    issuer,
		ttl:       ttl,
	}
}

func (p *JWTProvider) Generate(ctx context.Context, claims ports.TokenClaims) (ports.Token, error) {
	jwtClaims := jwtClaims{
		UserID: claims.UserID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    p.issuer,
			Subject:   claims.UserID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(p.ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaims)
	tokenString, err := token.SignedString([]byte(p.secretKey))
	if err != nil {
		return ports.Token{}, err
	}

	return ports.Token{Token: domain.Token{
		EncryptedToken: tokenString,
		TokenClaims: domain.TokenClaims{
			UserID: claims.UserID,
		},
	}}, nil
}

func (p *JWTProvider) Verify(ctx context.Context, tokenString string) (ports.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwtClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(p.secretKey), nil
	})

	if err != nil {
		return ports.TokenClaims{}, err
	}

	if claims, ok := token.Claims.(*jwtClaims); ok && token.Valid {
		return ports.TokenClaims{
			TokenClaims: domain.TokenClaims{
				UserID: claims.UserID,
			},
		}, nil
	}

	return ports.TokenClaims{}, errors.New("invalid token")
}
