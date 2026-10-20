package service

type Hasher interface {
	Hash(password string) ([]byte, error)
	Compare(password, hash []byte) error
}
