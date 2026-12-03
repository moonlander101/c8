package authclient

import "fmt"

const (
	OperationVerifyToken         = "verify_token"
	OperationFetchJWKS           = "fetch_jwks"
	OperationClaimTicket         = "claim_ticket"
	OperationGetUsername         = "get_username"
	OperationLoginServiceAccount = "login_service_account"
	OperationExecuteWithAuth     = "execute_with_auth"
)

// ClientError preserves response metadata and the original error across the SDK
// boundary. StatusCode is zero when no HTTP response was received. Local token
// rejections use 401 and the same codes as the auth service.
type ClientError struct {
	Operation  string
	StatusCode int
	Code       string
	Message    string
	Cause      error
}

func (e *ClientError) Error() string {
	return fmt.Sprintf("auth client %s (status %d, code %q): %s: %v", e.Operation, e.StatusCode, e.Code, e.Message, e.Cause)
}

func (e *ClientError) Unwrap() error { return e.Cause }

func tokenError(code string, cause error) error {
	return &ClientError{
		Operation: OperationVerifyToken, StatusCode: 401, Code: code,
		Message: "token rejected", Cause: cause,
	}
}
