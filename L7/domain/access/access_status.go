package access

import "L7/domain"

const (
	StatusUnknown domain.EventStatus = iota
	StatusActive
	StatusCancelled
)
