// Package visualizer implements a real-time combat audio/spectrum wave visualizer
// for sneedBot combat events, rendering Hero, Pet, and Enemy actions across multiple
// interactive visual modes, glyph styles, and speed presets.
package visualizer

// EventColor identifies the semantic event color of a combat wave pulse.
type EventColor uint8

const (
	ColorNone EventColor = iota

	// Combat events
	ColorPlayerHit // Steel Cyan: Player basic attacks
	ColorPetHit    // Amber Orange: Companion attacks
	ColorEnemyHit  // Crimson Red: Monster attacks
	ColorCrit      // Electric Gold: Critical strikes
	ColorDoubleHit // Vivid Magenta / Violet: Double hits
	ColorHeal      // Emerald / Lime Green: Lifesteal and HP recovery
	ColorMiss      // Ash / Smoke Gray: Dodged and missed attacks

	// Elemental Sorcery
	ColorSorceryEarth // Moss / Forest Green: Earth spells (Verdant Growth, Toxic Spores)
	ColorSorceryFire  // Blaze Red-Orange: Fire spells (Flame Burst, Molten Core)
	ColorSorceryWater // Azure / Sky Blue: Water spells (Cleansing Spring, Tidal Wave)
	ColorSorceryWind  // Gale / Pale Gold: Wind spells (Zephyr Flurry, Tailwind Surge)

	// Rewards and progression
	ColorLoot    // Shimmering Gold: Currencies, gems, and treasure drops
	ColorLevelUp // Radiant Pink: Level up milestones
	ColorDefeat  // Ghostly Purple: Slain monsters or fallen combatants
)

// ANSI prefix escapes for each visualizer event color (foreground)
var ansiColors = map[EventColor]string{
	ColorNone:         "",
	ColorPlayerHit:    "\033[96m",       // Bright Cyan
	ColorPetHit:       "\033[38;5;214m", // Amber / Warm Orange
	ColorEnemyHit:     "\033[91m",       // Bright Red
	ColorCrit:         "\033[93;1m",     // Bold Electric Yellow
	ColorDoubleHit:    "\033[95;1m",     // Bold Magenta
	ColorHeal:         "\033[92;1m",     // Bold Lime Green
	ColorMiss:         "\033[90m",       // Dim Ash Gray
	ColorSorceryEarth: "\033[38;5;34m",  // Forest Green
	ColorSorceryFire:  "\033[38;5;202m", // Fiery Orange-Red
	ColorSorceryWater: "\033[38;5;39m",  // Deep Sky Blue
	ColorSorceryWind:  "\033[38;5;226m", // Wind Golden Yellow
	ColorLoot:         "\033[38;5;220m", // Bright Gold
	ColorLevelUp:      "\033[38;5;213m", // Neon Pink
	ColorDefeat:       "\033[38;5;141m", // Spectral Purple
}

// ansiSolidColors provides combined foreground and background ANSI escapes
// so solid bars fill the entire terminal character cell edge-to-edge,
// completely eliminating font leading / line-spacing black bars between rows.
var ansiSolidColors = map[EventColor]string{
	ColorNone:         "",
	ColorPlayerHit:    "\033[96;106m",
	ColorPetHit:       "\033[38;5;214;48;5;214m",
	ColorEnemyHit:     "\033[91;101m",
	ColorCrit:         "\033[93;103;1m",
	ColorDoubleHit:    "\033[95;105;1m",
	ColorHeal:         "\033[92;102;1m",
	ColorMiss:         "\033[90;100m",
	ColorSorceryEarth: "\033[38;5;34;48;5;34m",
	ColorSorceryFire:  "\033[38;5;202;48;5;202m",
	ColorSorceryWater: "\033[38;5;39;48;5;39m",
	ColorSorceryWind:  "\033[38;5;226;48;5;226m",
	ColorLoot:         "\033[38;5;220;48;5;220m",
	ColorLevelUp:      "\033[38;5;213;48;5;213m",
	ColorDefeat:       "\033[38;5;141;48;5;141m",
}

const ansiReset = "\033[0m"

// AnsiEscape returns the ANSI escape string for the given event color.
func AnsiEscape(c EventColor) string {
	return ansiColors[c]
}

// AnsiSolidEscape returns combined foreground and background ANSI escape string
// so that solid blocks fill the entire cell with zero vertical or horizontal line gaps.
func AnsiSolidEscape(c EventColor) string {
	return ansiSolidColors[c]
}

// EventColorInfo provides metadata for the visualizer color legend.
type EventColorInfo struct {
	Name     string
	Owner    string
	Icon     string
	Color    EventColor
	ColorHex string
	Desc     string
}

// AllEventColors returns the canonical list of event color metadata for display in the Visualizer menu.
func AllEventColors() []EventColorInfo {
	return []EventColorInfo{
		{Name: "Hero Hit", Owner: "Player (Left)", Icon: "🗡️", Color: ColorPlayerHit, ColorHex: "Cyan", Desc: "Player basic hits"},
		{Name: "Pet Hit", Owner: "Pet (Mid)", Icon: "🐾", Color: ColorPetHit, ColorHex: "Amber", Desc: "Companion attacks"},
		{Name: "Enemy Hit", Owner: "Enemy (Right)", Icon: "👹", Color: ColorEnemyHit, ColorHex: "Red", Desc: "Monster hits"},
		{Name: "Critical", Owner: "Attacker", Icon: "⚡", Color: ColorCrit, ColorHex: "Gold", Desc: "Critical strikes"},
		{Name: "Double", Owner: "Attacker", Icon: "⚔️", Color: ColorDoubleHit, ColorHex: "Violet", Desc: "Double hits"},
		{Name: "Heal", Owner: "Beneficiary", Icon: "💚", Color: ColorHeal, ColorHex: "Emerald", Desc: "HP recovery"},
		{Name: "Earth", Owner: "Caster", Icon: "🪨", Color: ColorSorceryEarth, ColorHex: "Forest", Desc: "Verdant Growth, Spores"},
		{Name: "Fire", Owner: "Caster", Icon: "🔥", Color: ColorSorceryFire, ColorHex: "Flame", Desc: "Flame Burst, Molten Core"},
		{Name: "Water", Owner: "Caster", Icon: "💧", Color: ColorSorceryWater, ColorHex: "Azure", Desc: "Cleansing Spring, Tidal Wave"},
		{Name: "Wind", Owner: "Caster", Icon: "🌪️", Color: ColorSorceryWind, ColorHex: "Gold", Desc: "Zephyr Flurry, Tailwind Surge"},
		{Name: "Gems/Loot", Owner: "Player (Left)", Icon: "💎", Color: ColorLoot, ColorHex: "Gold", Desc: "Currencies, elemental gems"},
		{Name: "Miss/Dodge", Owner: "Attacker", Icon: "·", Color: ColorMiss, ColorHex: "Gray", Desc: "Missed attacks"},
	}
}
