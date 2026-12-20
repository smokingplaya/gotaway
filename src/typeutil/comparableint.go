package typeutil

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"
)

type ComparableInt struct {
	comparableOperator string
	inner int
}

func (ci ComparableInt) IsMatches(difInt int) bool {
	switch ci.comparableOperator {
	case ">": return ci.inner > difInt
	case ">=": return ci.inner >= difInt
	case "<": return ci.inner < difInt
	case "<=": return ci.inner <= difInt
	case "=": return ci.inner == difInt
	default:
		slog.Error("comparableint.IsMatches unknown operator", "operator", ci.comparableOperator)
		// ? todo should it panic
		panic("comparableint.IsMatches unknown operator, read the logs for more info")
	}
}

func deserialize(rawci string) (ci ComparableInt, err error) {
	rawci = strings.TrimSpace(rawci)

	var op string

	// todo it is stupid
	// but for now i do not have any idea how to make it better way 
	switch {
	case strings.HasPrefix(rawci, ">="):
		op = ">="
		rawci = rawci[2:]
	case strings.HasPrefix(rawci, "<="):
		op = "<="
		rawci = rawci[2:]
	case strings.HasPrefix(rawci, ">"):
		op = ">"
		rawci = rawci[1:]
	case strings.HasPrefix(rawci, "<"):
		op = "<"
		rawci = rawci[1:]
	case strings.HasPrefix(rawci, "="):
		op = "="
		rawci = rawci[1:]
	default:
		return ci, errors.New("invalid operator")
	}

	value, err := strconv.Atoi(strings.TrimSpace(rawci))
	if err != nil {
		return ci, err
	}

	ci = ComparableInt{
		comparableOperator: op,
		inner: value,
	}

	return ci, nil
}

func (ci *ComparableInt) UnmarshalText(data []byte) (err error) {
	deserialized, err := deserialize(string(data))

	if err == nil {
		*ci = deserialized
	}

	return
}

func (ci ComparableInt) MarshalText() ([]byte, error) {
	return []byte(ci.comparableOperator + strconv.Itoa(int(ci.inner))), nil
}