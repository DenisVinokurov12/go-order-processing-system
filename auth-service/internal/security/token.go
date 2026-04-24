package security

type TokenManager interface {
	GenerateToken(userId string) (string, error)
	ParseToken(token string) (string, error)
}
