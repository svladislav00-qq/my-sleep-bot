package storage

import "errors"

var (
	ErrUserNotFound   = errors.New("user not found")
	ErrRecordNotFound = errors.New("record not found")
	ErrRecordsEmpty   = errors.New("records can't be empty")
)
