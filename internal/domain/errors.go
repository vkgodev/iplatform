package domain

import "errors"

// Доменные ошибки.
var (
	// ErrNotFound — запись не существует (или soft-deleted).
	ErrNotFound = errors.New("not found")

	// ErrAlreadyExists — нарушение уникальности .
	ErrAlreadyExists = errors.New("already exists")

	// ErrConflict — конфликт состояния
	ErrConflict = errors.New("conflict")

	// ErrForbidden — аутентифицирован, но нет прав. 403 Forbidden.
	ErrForbidden = errors.New("forbidden")

	// ErrInvalidArgument — входные данные не проходят валидацию. → 400 Bad Request.
	ErrInvalidArgument = errors.New("invalid argument")

	// ErrUnexpectedState — 500 Internal Server Error
	ErrUnexpectedState = errors.New("unexpected state")
)

// Хелперы — упрощают проверку в usecase и transport.
func IsNotFound(err error) bool        { return errors.Is(err, ErrNotFound) }
func IsAlreadyExists(err error) bool   { return errors.Is(err, ErrAlreadyExists) }
func IsConflict(err error) bool        { return errors.Is(err, ErrConflict) }
func IsForbidden(err error) bool       { return errors.Is(err, ErrForbidden) }
func IsInvalidArgument(err error) bool { return errors.Is(err, ErrInvalidArgument) }
