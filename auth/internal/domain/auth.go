package domain

type AuthUser struct {
	ID           string `json:"id" bson:"_id"`
	Username     string `json:"username" bson:"username"`
	PasswordHash string `json:"password_hash" bson:"password_hash"`
	Metadata     any    `json:"metadata" bson:"metadata"`
}

type ServiceAccount struct {
	ID     string   `json:"id" bson:"_id"`
	Secret string   `json:"secret" bson:"secret"`
	Name   string   `json:"name" bson:"name"`
	Scopes []string `json:"scopes" bson:"scopes"`
}

type AuthToken struct {
	Subject   string `json:"sub" bson:"sub"`
	Type      string `json:"typ" bson:"typ"`
	CreatedAt int64  `json:"created_at" bson:"created_at"`
	ExpiresAt int64  `json:"expires_at" bson:"expires_at"`
}

const (
	TokenTypeUser           = "user"
	TokenTypeServiceAccount = "service_account"
)

type ServiceAccountToken struct {
	AuthToken
	Scopes []string `json:"scopes" bson:"scopes"`
}
