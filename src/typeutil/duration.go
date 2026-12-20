package typeutil

import "time"

// this struct is needed because of
// implementation of (de)serialization
type DurationSerded struct {
	time.Duration
}

// i kinda like this returns value variable predeclaration
func (cd *DurationSerded) UnmarshalText(data []byte) (err error) {
	duration, err := time.ParseDuration(string(data))

	if err != nil {
		return
	}

	cd.Duration = duration
	return
}

func (cd DurationSerded) MarshalText() ([]byte, error) {
	return []byte(cd.Duration.String()), nil
}