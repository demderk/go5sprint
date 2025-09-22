package apperrors

import "errors"

var (
	ErrInvalidArgumentCount = errors.New("expected 2 arguments")
	ErrZeroSteps            = errors.New("steps must be greater than zero")
	ErrZeroDuration         = errors.New("duration must be greater than zero")
	ErrZeroWeight           = errors.New("weight must be greater than zero")
	ErrZeroHeigth           = errors.New("height must be greater than zero")
	ErrUnknownTraining      = errors.New("неизвестный тип тренировки")
)
