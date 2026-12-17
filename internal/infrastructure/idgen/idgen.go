package idgen

import "github.com/google/uuid"

// UUID generates random (version 4) UUID strings.
type UUID struct{}

func New() UUID {
	return UUID{}
}

func (u UUID) NewID() string {
	return uuid.NewString()
}
