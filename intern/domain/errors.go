package domain

import "errors"

var (
	ErrNegativeUserID = errors.New("pass correct user id")
	ErrNegativeAmount = errors.New("pass positive amount")
)
