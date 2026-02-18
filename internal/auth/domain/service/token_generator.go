package service

type TokenGenerator interface {
	Generate(userID uint) (string, error)
	Validate(tokenString string) (uint, error)
}
