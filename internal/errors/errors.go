package errors

import (
	"errors"
)

var (
	ErrDBAlreadyInitialized     = errors.New("database is already initialized")
	ErrDBConnectionFailed       = errors.New("failed to connect to database")
	ErrConfigLoadFailed         = errors.New("failed to load application config")
	ErrLoggerFileCreationFailed = errors.New("cannot create log file")
)
