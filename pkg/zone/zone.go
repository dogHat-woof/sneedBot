package zone

import (
	"fmt"
	"strings"
)

type ID int

const (
	Unknown ID = iota
	Arena
	Grasslands
	Dungeon
)

// String implementation provides human-readable output and JSON serialization support
func (z ID) String() string {
	switch z {
	case Arena:
		return "Arena"
	case Grasslands:
		return "Grasslands"
	case Dungeon:
		return "Dungeon"
	default:
		return "Unknown"
	}
}

// MarshalJSON serializes the zone ID as a lowercase string
func (z ID) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("%q", strings.ToLower(z.String()))), nil
}

func (z *ID) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)

	switch strings.ToLower(s) {
	case "grasslands":
		*z = Grasslands
	case "arena":
		*z = Arena
	case "dungeon":
		*z = Dungeon
	case "unknown":
		*z = Unknown
	default:
		return fmt.Errorf("unknown zone string: %s", s)
	}
	return nil
}
