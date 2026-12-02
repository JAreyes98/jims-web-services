package domain

import "errors"

var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource already exists")
	ErrValidation        = errors.New("validation error")
	ErrInvalidState      = errors.New("invalid state transition")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrOverReceipt       = errors.New("received quantity exceeds ordered quantity")
	ErrProductNotInOrder = errors.New("product does not belong to purchase order")
)
