package domain

type Ticket struct {
	ID        string `json:"id" bson:"_id"`
	IssuedBy  string `json:"issued_by" bson:"issued_by"`
	CreatedAt int64  `json:"created_at" bson:"created_at"`
	ExpiresAt int64  `json:"expires_at" bson:"expires_at"`
	Claimed   bool   `json:"claimed" bson:"claimed"`
}
