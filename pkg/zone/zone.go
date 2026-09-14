package zone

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
