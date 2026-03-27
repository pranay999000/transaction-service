package http

import "errors"

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrAccountAlreadyExists = errors.New("account with this document number already exists")
	ErrInvalidOperationType = errors.New("invalid operation type")
	ErrInvalidAmount        = errors.New("amount must be greater than zero")
	ErrEmptyDocumentNumber  = errors.New("document number cannot be empty")
)
