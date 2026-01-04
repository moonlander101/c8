package domain

type Token struct {
	EncryptedToken string
	TokenClaims
}

type TokenClaims struct {
	UserID string
}
