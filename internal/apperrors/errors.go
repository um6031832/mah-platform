package apperrors

import "errors"

var (
	//register

	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrCodeExpired           = errors.New("verification code expired")
	ErrCodeNotFound          = errors.New("verification code not found")
	ErrInvalidCode           = errors.New("invalid verification code")
	ErrSendVerificationCode  = errors.New("send to verification code")
	ErrFindTempUser          = errors.New("find temp user")

	//twt
	ErrInvalidToken = errors.New("invalid token")
	ErrTokenExpired = errors.New("token expired")
)
