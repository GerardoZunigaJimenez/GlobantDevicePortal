package service

import "errors"

var (
	ErrInvalidInput        = errors.New("invalid participant calendar input")
	ErrParticipantNotFound = errors.New("participant not found")
)
