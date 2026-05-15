package constants

import "errors"

var (
	ErrLoggerNotInitialized = errors.New("logger not initialized: call ilogging.CreateLogger before appending to log file")
)
