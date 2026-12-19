package domain

import "errors"

var (
	ErrNegativeUserID = errors.New("pass correct user id")
	ErrNegativeAmount = errors.New("pass positive amount")
	ErrEmptyCurrency  = errors.New("currency lack")
	ErrEmptyType      = errors.New("type lack")
	ErrStorage        = errors.New("storage error")
)
