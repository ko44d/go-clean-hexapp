package clock

import "time"

// System is a Clock backed by the system time.
type System struct{}

func New() System {
	return System{}
}

func (s System) Now() time.Time {
	return time.Now()
}
