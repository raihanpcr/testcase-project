package app

type PasswordHasher interface {
	Hash(password string) (string, error)
	Check(password, hashed string) bool
}