//go:generate go tool mockgen -source=dependency.go -destination=mocks/mock_dependency.go -package=mocks

package task

import "time"

// Clock returns the current time. It is injected so that tests can fix the
// time and assert exact timestamps.
type Clock interface {
	Now() time.Time
}

// IDGenerator returns a new unique identifier. It is injected so that tests
// can fix the ID and assert it exactly.
type IDGenerator interface {
	NewID() string
}
