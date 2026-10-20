// Package ui provides ANSI color theming, styled layout building, responsive badge packing,
// and menu formatters for the sneedBot terminal user interface.
package ui

import (
	"fmt"
	"strings"
	"sync"

	"github.com/fatih/color"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
)

// RGB represents an immutable 3-component red, green, blue color tuple.
// Using a fixed-size array guarantees compile-time bounds safety, prevents nil pointer
// or slice length runtime panics, and avoids heap allocations when passing color tuples.
type RGB [3]int

// R returns the red component (0-255).
func (c RGB) R() int { return c[0] }

// G returns the green component (0-255).
func (c RGB) G() int { return c[1] }

// B returns the blue component (0-255).
func (c RGB) B() int { return c[2] }

// Color constructs a fatih/color.Color pointer from this RGB tuple.
func (c RGB) Color() *color.Color {
	return color.RGB(c[0], c[1], c[2])
}

// Bold constructs a bold fatih/color.Color pointer from this RGB tuple.
func (c RGB) Bold() *color.Color {
	return color.RGB(c[0], c[1], c[2]).Add(color.Bold)
}

// Palette holds the RGB definitions for creating a cohesive color scheme.
type Palette struct {
	Blue        RGB
	LightBlue   RGB
	DarkBlue    RGB
	Green       RGB
	LightGreen  RGB
	Purple      RGB
	LightPurple RGB
	Pink        RGB
	LightPink   RGB
	Orange      RGB
	LightOrange RGB
	White       RGB
	Grey        RGB
	Red         RGB
	LightRed    RGB
	Lavender    RGB
	Yellow      RGB
	LightYellow RGB
	Gold        RGB
	Olive       RGB
	Brown       RGB
}

// Gray returns the Grey RGB color component, supporting both American and British spellings.
func (p Palette) Gray() RGB { return p.Grey }

var PastelPalette = Palette{
	Blue:        RGB{135, 196, 210},
	LightBlue:   RGB{182, 224, 246},
	DarkBlue:    RGB{58, 102, 140},
	Green:       RGB{138, 218, 178},
	LightGreen:  RGB{190, 235, 200},
	Purple:      RGB{185, 176, 232},
	LightPurple: RGB{214, 188, 230},
	Pink:        RGB{242, 178, 209},
	LightPink:   RGB{252, 216, 233},
	Orange:      RGB{255, 175, 136},
	LightOrange: RGB{255, 212, 166},
	White:       RGB{250, 248, 252},
	Grey:        RGB{160, 168, 182},
	Red:         RGB{238, 142, 148},
	LightRed:    RGB{252, 198, 196},
	Lavender:    RGB{196, 186, 238},
	Yellow:      RGB{253, 224, 126},
	LightYellow: RGB{255, 241, 182},
	Gold:        RGB{243, 206, 114},
	Olive:       RGB{168, 196, 138},
	Brown:       RGB{204, 176, 150},
}

var NeonPalette = Palette{
	Blue:        RGB{0, 229, 255},
	LightBlue:   RGB{130, 245, 255},
	DarkBlue:    RGB{18, 52, 168},
	Green:       RGB{57, 255, 20},
	LightGreen:  RGB{166, 255, 77},
	Purple:      RGB{184, 75, 255},
	LightPurple: RGB{224, 155, 255},
	Pink:        RGB{255, 42, 181},
	LightPink:   RGB{255, 138, 222},
	Orange:      RGB{255, 110, 0},
	LightOrange: RGB{255, 168, 50},
	White:       RGB{245, 255, 255},
	Grey:        RGB{130, 145, 170},
	Red:         RGB{255, 30, 86},
	LightRed:    RGB{255, 95, 135},
	Lavender:    RGB{168, 140, 255},
	Yellow:      RGB{255, 240, 31},
	LightYellow: RGB{255, 252, 120},
	Gold:        RGB{255, 214, 10},
	Olive:       RGB{185, 245, 30},
	Brown:       RGB{195, 88, 45},
}

var CatppuccinPalette = Palette{
	Blue:        RGB{116, 199, 236}, // Sapphire (#74c7ec)
	LightBlue:   RGB{137, 220, 235}, // Sky (#89dceb)
	DarkBlue:    RGB{30, 30, 46},    // Base (#1e1e2e)
	Green:       RGB{166, 227, 161}, // Green (#a6e3a1)
	LightGreen:  RGB{148, 226, 213}, // Teal (#94e2d5)
	Purple:      RGB{203, 166, 247}, // Mauve (#cba6f7)
	LightPurple: RGB{245, 224, 220}, // Rosewater (#f5e0dc)
	Pink:        RGB{245, 194, 231}, // Pink (#f5c2e7)
	LightPink:   RGB{242, 205, 205}, // Flamingo (#f2cdcd)
	Orange:      RGB{250, 179, 135}, // Peach (#fab387)
	LightOrange: RGB{252, 205, 172},
	White:       RGB{205, 214, 244}, // Text (#cdd6f4)
	Grey:        RGB{147, 153, 178}, // Overlay2 (#9399b2)
	Red:         RGB{243, 139, 168}, // Red (#f38ba8)
	LightRed:    RGB{235, 160, 172}, // Maroon (#eba0ac)
	Lavender:    RGB{180, 190, 254}, // Lavender (#b4befe)
	Yellow:      RGB{249, 226, 175}, // Yellow (#f9e2af)
	LightYellow: RGB{253, 239, 205},
	Gold:        RGB{245, 210, 135},
	Olive:       RGB{178, 215, 155},
	Brown:       RGB{180, 142, 125},
}

var TokyoNightPalette = Palette{
	Blue:        RGB{122, 162, 247}, // Tokyo Blue (#7aa2f7)
	LightBlue:   RGB{125, 207, 255}, // Tokyo Cyan (#7dcfff)
	DarkBlue:    RGB{36, 40, 59},    // Tokyo Dark (#24283b)
	Green:       RGB{158, 206, 106}, // Tokyo Green (#9ece6a)
	LightGreen:  RGB{115, 218, 202}, // Tokyo Teal (#73daca)
	Purple:      RGB{187, 154, 247}, // Tokyo Magenta (#bb9af7)
	LightPurple: RGB{214, 185, 255},
	Pink:        RGB{247, 118, 142}, // Tokyo Red/Pink (#f7768e)
	LightPink:   RGB{255, 165, 185},
	Orange:      RGB{255, 158, 100}, // Tokyo Orange (#ff9e64)
	LightOrange: RGB{255, 188, 140},
	White:       RGB{192, 202, 245}, // Tokyo Text (#c0caf5)
	Grey:        RGB{120, 130, 175}, // Tokyo Slate (#7882af)
	Red:         RGB{247, 118, 142}, // Tokyo Red (#f7768e)
	LightRed:    RGB{255, 138, 160},
	Lavender:    RGB{180, 165, 245},
	Yellow:      RGB{224, 175, 104}, // Tokyo Yellow (#e0af68)
	LightYellow: RGB{245, 210, 145},
	Gold:        RGB{224, 175, 80},
	Olive:       RGB{155, 188, 115},
	Brown:       RGB{165, 120, 95},
}

var GruvboxPalette = Palette{
	Blue:        RGB{131, 165, 152}, // #83a598 (Bright Blue)
	LightBlue:   RGB{142, 192, 124}, // #8ec07c (Aqua)
	DarkBlue:    RGB{40, 40, 40},    // #282828 (Dark bg)
	Green:       RGB{184, 187, 38},  // #b8bb26 (Bright Green)
	LightGreen:  RGB{142, 192, 124}, // #8ec07c
	Purple:      RGB{211, 134, 155}, // #d3869b (Bright Purple)
	LightPurple: RGB{213, 196, 161}, // #d5c4a1 (Light beige)
	Pink:        RGB{211, 134, 155}, // #d3869b
	LightPink:   RGB{228, 168, 184},
	Orange:      RGB{254, 128, 25},  // #fe8019 (Bright Orange)
	LightOrange: RGB{250, 189, 47},  // #fabd2f
	White:       RGB{235, 219, 178}, // #ebdbb2 (Light text)
	Grey:        RGB{146, 131, 116}, // #928374 (Gray)
	Red:         RGB{251, 73, 52},   // #fb4934 (Bright Red)
	LightRed:    RGB{234, 105, 98},  // #ea6962
	Lavender:    RGB{189, 174, 147}, // #bdae93
	Yellow:      RGB{250, 189, 47},  // #fabd2f (Bright Yellow)
	LightYellow: RGB{250, 189, 47},
	Gold:        RGB{215, 153, 33},  // #d79921
	Olive:       RGB{152, 151, 26},  // #98971a
	Brown:       RGB{168, 153, 132}, // #a89984
}

var GothamPalette = Palette{
	Blue:        RGB{31, 122, 140},  // #1f7a8c (Oceanic Blue)
	LightBlue:   RGB{89, 156, 171},  // #599cab (Icy Blue)
	DarkBlue:    RGB{10, 15, 20},    // #0a0f14 (Gotham Dark Base)
	Green:       RGB{38, 169, 139},  // #26a98b (Gotham Green)
	LightGreen:  RGB{53, 181, 151},  // #35b597 (Aqua Green)
	Purple:      RGB{136, 140, 166}, // #888ca6 (Slate Purple)
	LightPurple: RGB{164, 168, 196}, // #a4a8c4 (Pale Lilac)
	Pink:        RGB{210, 105, 55},  // #d26937 (Copper Pink)
	LightPink:   RGB{237, 181, 75},
	Orange:      RGB{210, 105, 55},  // #d26937 (Copper Orange)
	LightOrange: RGB{223, 149, 71},  // #df9547
	White:       RGB{153, 209, 206}, // #99d1ce (Gotham Icy White)
	Grey:        RGB{78, 81, 102},   // #4e5166 (Gotham Slate)
	Red:         RGB{194, 49, 39},   // #c23127 (Gotham Red)
	LightRed:    RGB{210, 105, 55},
	Lavender:    RGB{123, 132, 156}, // #7b849c
	Yellow:      RGB{237, 181, 75},  // #edb54b (Gotham Yellow)
	LightYellow: RGB{244, 209, 135},
	Gold:        RGB{237, 181, 75},
	Olive:       RGB{42, 168, 137},  // #2aa889
	Brown:       RGB{104, 87, 66},   // #685742
}

var PandaPalette = Palette{
	Blue:        RGB{111, 193, 255}, // #6fc1ff (Panda Blue)
	LightBlue:   RGB{148, 212, 255}, // #94d4ff (Sky Blue)
	DarkBlue:    RGB{41, 42, 43},    // #292a2b (Panda Dark Base)
	Green:       RGB{25, 249, 216},  // #19f9d8 (Electric Mint Green)
	LightGreen:  RGB{102, 249, 226}, // #66f9e2 (Light Mint)
	Purple:      RGB{176, 132, 235}, // #b084eb (Panda Mauve)
	LightPurple: RGB{204, 163, 245}, // #cca3f5 (Light Lilac)
	Pink:        RGB{255, 117, 181}, // #ff75b5 (Panda Pink)
	LightPink:   RGB{255, 158, 200},
	Orange:      RGB{255, 184, 108}, // #ffb86c (Panda Peach)
	LightOrange: RGB{255, 203, 133},
	White:       RGB{230, 230, 230}, // #e6e6e6 (Panda White text)
	Grey:        RGB{138, 145, 153}, // #8a9199 (Panda Grey)
	Red:         RGB{255, 44, 109},  // #ff2c6d (Vivid Red)
	LightRed:    RGB{255, 102, 148},
	Lavender:    RGB{197, 163, 255}, // #c5a3ff
	Yellow:      RGB{255, 216, 102}, // #ffd866 (Panda Yellow)
	LightYellow: RGB{255, 229, 153},
	Gold:        RGB{255, 203, 133},
	Olive:       RGB{160, 232, 136}, // #a0e888
	Brown:       RGB{196, 152, 112}, // #c49870
}

var GrayscalePalette = Palette{
	Blue:        RGB{160, 160, 160},
	LightBlue:   RGB{220, 220, 220},
	DarkBlue:    RGB{40, 40, 40},
	Green:       RGB{190, 190, 190},
	LightGreen:  RGB{240, 240, 240},
	Purple:      RGB{145, 145, 145},
	LightPurple: RGB{210, 210, 210},
	Pink:        RGB{175, 175, 175},
	LightPink:   RGB{225, 225, 225},
	Orange:      RGB{185, 185, 185},
	LightOrange: RGB{230, 230, 230},
	White:       RGB{250, 250, 250},
	Grey:        RGB{120, 120, 120},
	Red:         RGB{135, 135, 135},
	LightRed:    RGB{170, 170, 170},
	Lavender:    RGB{180, 180, 180},
	Yellow:      RGB{205, 205, 205},
	LightYellow: RGB{245, 245, 245},
	Gold:        RGB{215, 215, 215},
	Olive:       RGB{150, 150, 150},
	Brown:       RGB{130, 130, 130},
}

// Theme holds all of the fatih color themes and UI styling tokens.
type Theme struct {
	Name string
	// Colors
	Blue        *color.Color
	LightBlue   *color.Color
	DarkBlue    *color.Color
	Green       *color.Color
	LightGreen  *color.Color
	Purple      *color.Color
	LightPurple *color.Color
	Pink        *color.Color
	LightPink   *color.Color
	Orange      *color.Color
	LightOrange *color.Color
	White       *color.Color
	Grey        *color.Color
	Gray        *color.Color // Alias for Grey
	Red         *color.Color
	LightRed    *color.Color
	Lavender    *color.Color
	Yellow      *color.Color
	LightYellow *color.Color
	Gold        *color.Color
	Olive       *color.Color
	Brown       *color.Color

	// Colors Bold
	BlueBold        *color.Color
	LightBlueBold   *color.Color
	DarkBlueBold    *color.Color
	GreenBold       *color.Color
	LightGreenBold  *color.Color
	PurpleBold      *color.Color
	LightPurpleBold *color.Color
	PinkBold        *color.Color
	LightPinkBold   *color.Color
	OrangeBold      *color.Color
	LightOrangeBold *color.Color
	WhiteBold       *color.Color
	GreyBold        *color.Color
	GrayBold        *color.Color // Alias for GreyBold
	RedBold         *color.Color
	LightRedBold    *color.Color
	LavenderBold    *color.Color
	YellowBold      *color.Color
	LightYellowBold *color.Color
	GoldBold        *color.Color
	OliveBold       *color.Color
	BrownBold       *color.Color

	// Stats
	Strength   *color.Color
	Dexterity  *color.Color
	Resolve    *color.Color
	Agility    *color.Color
	Lethality  *color.Color
	Luck       *color.Color
	MinHit     *color.Color
	MaxHit     *color.Color
	Heal       *color.Color
	AutoHealer *color.Color // Semantic alias for Heal / recovery
	MaxHP      *color.Color
	Interval   *color.Color
	HitChance  *color.Color
	CritChance *color.Color
	CritDamage *color.Color
	LifeSteal  *color.Color
	Lifesteal  *color.Color // Idiomatic casing alias for LifeSteal
	DoubleHit  *color.Color

	// Currencies & Exploration
	Iron   *color.Color
	Silver *color.Color
	Ticket *color.Color
	XP     *color.Color
	Loot   *color.Color

	// Stats Bold
	StrengthBold   *color.Color
	DexterityBold  *color.Color
	ResolveBold    *color.Color
	AgilityBold    *color.Color
	LethalityBold  *color.Color
	LuckBold       *color.Color
	MinHitBold     *color.Color
	MaxHitBold     *color.Color
	HealBold       *color.Color
	AutoHealerBold *color.Color // Semantic alias for HealBold
	MaxHPBold      *color.Color
	IntervalBold   *color.Color
	HitChanceBold  *color.Color
	CritChanceBold *color.Color
	CritDamageBold *color.Color
	LifeStealBold  *color.Color
	LifestealBold  *color.Color // Idiomatic casing alias for LifeStealBold
	DoubleHitBold  *color.Color

	// Currencies Bold
	IronBold   *color.Color
	SilverBold *color.Color
	TicketBold *color.Color
	XPBold     *color.Color
	LootBold   *color.Color

	// Menu
	Header        *color.Color
	AltHeader     *color.Color
	Text          *color.Color
	TextBold      *color.Color
	TextItalic    *color.Color
	AltText       *color.Color
	AltTextBold   *color.Color
	Highlight     *color.Color
	Footer        *color.Color
	XPBar         *color.Color
	HPBar         *color.Color
	QuestInProg   *color.Color
	QuestComplete *color.Color

	// Messages
	Notify  *color.Color
	Hint    *color.Color
	Success *color.Color
	Error   *color.Color

	// Combat
	Combat      *color.Color
	MissedHit   *color.Color
	Hit         *color.Color
	CritHit     *color.Color
	Sneed       *color.Color
	SneedBold   *color.Color
	Pet         *color.Color
	PetBold     *color.Color
	Monster     *color.Color
	MonsterBold *color.Color
	Victory     *color.Color
	VictoryBold *color.Color

	// Inputs
	InputBracket *color.Color
	InputMessage *color.Color
	ID           *color.Color

	// UI Tokens
	OpenBracket  string
	CloseBracket string
	Pipe         string
	Colon        string
	Tilde        string
	InputBuffer  string

	// Rarities
	RarityCommon   *color.Color
	RarityUncommon *color.Color
	RarityRare     *color.Color
	RarityEpic     *color.Color
	RarityMythic   *color.Color
}

// ThemeDefinition encapsulates metadata, palette colors, and aliases for a UI theme.
type ThemeDefinition struct {
	ID          string
	DisplayName string
	Description string
	Aliases     []string
	Palette     Palette
	BaseTheme   *Theme
	Swatch      string
}

// themeDefinitions forms the single table-driven registry of all game themes.
var themeDefinitions = []ThemeDefinition{
	{
		ID:          "pastel",
		DisplayName: "Pastel",
		Description: "Soft, gentle candy tones with clean contrast",
		Aliases:     []string{"default", "soft"},
		Palette:     PastelPalette,
	},
	{
		ID:          "neon",
		DisplayName: "Neon",
		Description: "Vibrant high-contrast electric cyberpunk palette",
		Aliases:     []string{"cyberpunk", "electric"},
		Palette:     NeonPalette,
	},
	{
		ID:          "catppuccin",
		DisplayName: "Catppuccin",
		Description: "Soothing pastel-mocha palette for night owls",
		Aliases:     []string{"mocha", "catppuccinmocha"},
		Palette:     CatppuccinPalette,
	},
	{
		ID:          "tokyonight",
		DisplayName: "Tokyo Night",
		Description: "Dark cyberpunk neon nocturne inspired by Tokyo",
		Aliases:     []string{"tokyo"},
		Palette:     TokyoNightPalette,
	},
	{
		ID:          "gruvbox",
		DisplayName: "Gruvbox",
		Description: "Warm retro groove aesthetic with earthy autumn tones",
		Aliases:     []string{"gruv"},
		Palette:     GruvboxPalette,
	},
	{
		ID:          "gotham",
		DisplayName: "Gotham",
		Description: "Moody deep oceanic night palette with icy accents",
		Aliases:     []string{},
		Palette:     GothamPalette,
	},
	{
		ID:          "panda",
		DisplayName: "Panda",
		Description: "Sleek modern dark theme with vivid mint and candy hues",
		Aliases:     []string{"pandasyntax"},
		Palette:     PandaPalette,
	},
	{
		ID:          "grayscale",
		DisplayName: "Grayscale",
		Description: "Minimalist high-contrast monochrome terminal style",
		Aliases:     []string{"monochrome", "mono", "grey", "gray"},
		Palette:     GrayscalePalette,
	},
}

var (
	themeRegistry = map[string]*ThemeDefinition{}
	themeOrder    []string
	initOnce      sync.Once
)

func normalizeThemeKey(name string) string {
	return strings.ToLower(strings.TrimSpace(strings.ReplaceAll(name, "-", "")))
}

func initThemes() {
	themeOrder = make([]string, 0, len(themeDefinitions))
	for i := range themeDefinitions {
		def := &themeDefinitions[i]
		normID := normalizeThemeKey(def.ID)
		def.ID = normID
		def.BaseTheme = setThemes(def.ID, def.Palette)
		def.Swatch = renderSwatch(def.BaseTheme)

		themeRegistry[normID] = def
		themeOrder = append(themeOrder, normID)

		for _, alias := range def.Aliases {
			normAlias := normalizeThemeKey(alias)
			if normAlias != "" {
				themeRegistry[normAlias] = def
			}
		}
	}
}

func init() {
	initOnce.Do(initThemes)
}

func renderSwatch(t *Theme) string {
	return t.Blue.Sprint("■") +
		t.LightBlue.Sprint("■") +
		t.Green.Sprint("■") +
		t.LightGreen.Sprint("■") +
		t.Purple.Sprint("■") +
		t.Pink.Sprint("■") +
		t.Orange.Sprint("■") +
		t.Yellow.Sprint("■") +
		t.Red.Sprint("■") +
		t.Lavender.Sprint("■")
}

// AvailableThemes returns the slice of all supported theme names in display order.
func AvailableThemes() []string {
	initOnce.Do(initThemes)
	themes := make([]string, len(themeOrder))
	copy(themes, themeOrder)
	return themes
}

// NextTheme returns the theme following current in cyclic order.
func NextTheme(current string) string {
	initOnce.Do(initThemes)
	norm := NormalizeThemeName(current)
	for i, t := range themeOrder {
		if t == norm {
			return themeOrder[(i+1)%len(themeOrder)]
		}
	}
	return themeOrder[0]
}

// NormalizeThemeName maps user input and aliases to standard theme identifiers.
func NormalizeThemeName(name string) string {
	initOnce.Do(initThemes)
	norm := normalizeThemeKey(name)
	if def, ok := themeRegistry[norm]; ok {
		return def.ID
	}
	return "pastel"
}

// ThemeDisplayName returns the user-facing display name.
func ThemeDisplayName(name string) string {
	initOnce.Do(initThemes)
	id := NormalizeThemeName(name)
	if def, ok := themeRegistry[id]; ok {
		return def.DisplayName
	}
	return "Pastel"
}

// ThemeDescription returns a brief aesthetic summary of the theme.
func ThemeDescription(name string) string {
	initOnce.Do(initThemes)
	id := NormalizeThemeName(name)
	if def, ok := themeRegistry[id]; ok {
		return def.Description
	}
	return "Soft, gentle candy tones with clean contrast"
}

// ThemeSwatch returns a colored block swatch showcasing the theme's core colors.
// Lookups are O(1) and pre-computed with zero heap allocations.
func ThemeSwatch(name string) string {
	initOnce.Do(initThemes)
	id := NormalizeThemeName(name)
	if def, ok := themeRegistry[id]; ok {
		return def.Swatch
	}
	return themeRegistry["pastel"].Swatch
}

// NewTheme constructs a Theme based on the theme name ("pastel", "neon", "catppuccin", etc.).
// Returns a shallow copy of the cached base theme, allowing callers to safely mutate
// instance-specific fields (such as InputBuffer) without thread-safety risks or altering
// the shared theme cache, while eliminating runtime color allocation overhead.
func NewTheme(name string) *Theme {
	initOnce.Do(initThemes)
	id := NormalizeThemeName(name)
	def, ok := themeRegistry[id]
	if !ok {
		def = themeRegistry["pastel"]
	}
	themeCopy := *def.BaseTheme
	return &themeCopy
}

// setThemes accepts a palette then builds the colors and returns a populated Theme.
func setThemes(name string, p Palette) *Theme {
	getColor := func(rgb RGB) *color.Color {
		return rgb.Color()
	}

	grey := getColor(p.Grey)
	greyBold := getColor(p.Grey).Add(color.Bold)
	heal := getColor(p.Yellow)
	healBold := getColor(p.Yellow).Add(color.Bold)
	lifesteal := getColor(p.Lavender)
	lifestealBold := getColor(p.Lavender).Add(color.Bold)

	theme := &Theme{
		Name: name,
		// Raw colors
		Blue:            getColor(p.Blue),
		BlueBold:        getColor(p.Blue).Add(color.Bold),
		LightBlue:       getColor(p.LightBlue),
		LightBlueBold:   getColor(p.LightBlue).Add(color.Bold),
		DarkBlue:        getColor(p.DarkBlue),
		DarkBlueBold:    getColor(p.DarkBlue).Add(color.Bold),
		Green:           getColor(p.Green),
		GreenBold:       getColor(p.Green).Add(color.Bold),
		LightGreen:      getColor(p.LightGreen),
		LightGreenBold:  getColor(p.LightGreen).Add(color.Bold),
		Purple:          getColor(p.Purple),
		PurpleBold:      getColor(p.Purple).Add(color.Bold),
		LightPurple:     getColor(p.LightPurple),
		LightPurpleBold: getColor(p.LightPurple).Add(color.Bold),
		Pink:            getColor(p.Pink),
		PinkBold:        getColor(p.Pink).Add(color.Bold),
		LightPink:       getColor(p.LightPink),
		LightPinkBold:   getColor(p.LightPink).Add(color.Bold),
		Orange:          getColor(p.Orange),
		OrangeBold:      getColor(p.Orange).Add(color.Bold),
		LightOrange:     getColor(p.LightOrange),
		LightOrangeBold: getColor(p.LightOrange).Add(color.Bold),
		White:           getColor(p.White),
		WhiteBold:       getColor(p.White).Add(color.Bold),
		Grey:            grey,
		GreyBold:        greyBold,
		Gray:            grey,
		GrayBold:        greyBold,
		Red:             getColor(p.Red),
		RedBold:         getColor(p.Red).Add(color.Bold),
		LightRed:        getColor(p.LightRed),
		LightRedBold:    getColor(p.LightRed).Add(color.Bold),
		Lavender:        lifesteal,
		LavenderBold:    lifestealBold,
		Yellow:          heal,
		YellowBold:      healBold,
		LightYellow:     getColor(p.LightYellow),
		LightYellowBold: getColor(p.LightYellow).Add(color.Bold),
		Gold:            getColor(p.Gold),
		GoldBold:        getColor(p.Gold).Add(color.Bold),
		Olive:           getColor(p.Olive),
		OliveBold:       getColor(p.Olive).Add(color.Bold),
		Brown:           getColor(p.Brown),
		BrownBold:       getColor(p.Brown).Add(color.Bold),

		// Stats
		Strength:      getColor(p.Red),
		StrengthBold:  getColor(p.Red).Add(color.Bold),
		Dexterity:     getColor(p.Blue),
		DexterityBold: getColor(p.Blue).Add(color.Bold),
		Resolve:       getColor(p.Purple),
		ResolveBold:   getColor(p.Purple).Add(color.Bold),
		Agility:       getColor(p.Green),
		AgilityBold:   getColor(p.Green).Add(color.Bold),
		Lethality:     getColor(p.Orange),
		LethalityBold: getColor(p.Orange).Add(color.Bold),
		Luck:          getColor(p.Pink),
		LuckBold:      getColor(p.Pink).Add(color.Bold),

		// Combat stats
		MinHit:         getColor(p.LightBlue),
		MinHitBold:     getColor(p.LightBlue).Add(color.Bold),
		MaxHit:         getColor(p.LightBlue),
		MaxHitBold:     getColor(p.LightBlue).Add(color.Bold),
		Heal:           heal,
		HealBold:       healBold,
		AutoHealer:     heal,
		AutoHealerBold: healBold,
		MaxHP:          getColor(p.LightRed),
		MaxHPBold:      getColor(p.LightRed).Add(color.Bold),
		Interval:       getColor(p.LightGreen),
		IntervalBold:   getColor(p.LightGreen).Add(color.Bold),
		HitChance:      getColor(p.LightPurple),
		HitChanceBold:  getColor(p.LightPurple).Add(color.Bold),
		CritChance:     getColor(p.LightPink),
		CritChanceBold: getColor(p.LightPink).Add(color.Bold),
		CritDamage:     getColor(p.LightOrange),
		CritDamageBold: getColor(p.LightOrange).Add(color.Bold),
		LifeSteal:      lifesteal,
		LifeStealBold:  lifestealBold,
		Lifesteal:      lifesteal,
		LifestealBold:  lifestealBold,
		DoubleHit:      getColor(p.Orange),
		DoubleHitBold:  getColor(p.Orange).Add(color.Bold),

		// Currencies & Exploration
		Iron:       grey,
		IronBold:   greyBold,
		Silver:     getColor(p.Gold),
		SilverBold: getColor(p.Gold).Add(color.Bold),
		Ticket:     getColor(p.LightPink),
		TicketBold: getColor(p.LightPink).Add(color.Bold),
		XP:         getColor(p.White),
		XPBold:     getColor(p.White).Add(color.Bold),
		Loot:       getColor(p.LightYellow),
		LootBold:   getColor(p.LightYellow).Add(color.Bold),

		// Menu Themes
		Header:        getColor(p.Blue).Add(color.Bold),
		AltHeader:     getColor(p.LightPurple).Add(color.Bold, color.Underline),
		Text:          getColor(p.LightBlue),
		TextBold:      getColor(p.LightBlue).Add(color.Bold),
		TextItalic:    getColor(p.LightBlue).Add(color.Italic),
		AltText:       getColor(p.Green),
		AltTextBold:   getColor(p.Green).Add(color.Bold),
		Highlight:     getColor(p.DarkBlue).AddBgRGB(p.White[0], p.White[1], p.White[2]),
		Footer:        getColor(p.Purple),
		XPBar:         getColor(p.White).AddBgRGB(p.LightPurple[0], p.LightPurple[1], p.LightPurple[2]),
		HPBar:         getColor(p.White).AddBgRGB(p.Red[0], p.Red[1], p.Red[2]),
		QuestInProg:   getColor(p.White).AddBgRGB(p.Red[0], p.Red[1], p.Red[2]),
		QuestComplete: getColor(p.White).AddBgRGB(p.Green[0], p.Green[1], p.Green[2]),

		// Messages
		Notify:  getColor(p.Orange).Add(color.Italic),
		Hint:    getColor(p.LightYellow).Add(color.Italic),
		Success: getColor(p.Green).Add(color.Bold),
		Error:   getColor(p.Red).Add(color.Italic, color.Bold),

		// Combat
		Combat:      getColor(p.LightBlue).Add(color.Bold),
		MissedHit:   getColor(p.LightRed).Add(color.Italic),
		Hit:         getColor(p.LightBlue),
		CritHit:     getColor(p.Yellow).Add(color.Bold),
		Sneed:       getColor(p.Blue),
		SneedBold:   getColor(p.Blue).Add(color.Bold),
		Pet:         getColor(p.Green),
		PetBold:     getColor(p.Green).Add(color.Bold),
		Monster:     getColor(p.Red),
		MonsterBold: getColor(p.Red).Add(color.Bold),
		Victory:     getColor(p.Gold),
		VictoryBold: getColor(p.Gold).Add(color.Bold),

		// Input Functions
		InputBracket: getColor(p.Blue).Add(color.Bold),
		InputMessage: getColor(p.LightBlue).Add(color.Bold),
		ID:           getColor(p.Pink).Add(color.Bold),

		// Rarities
		RarityCommon:   getColor(p.White).Add(color.Bold),
		RarityUncommon: getColor(p.LightGreen).Add(color.Bold),
		RarityRare:     getColor(p.LightBlue).Add(color.Bold),
		RarityEpic:     getColor(p.Pink).Add(color.Bold),
		RarityMythic:   getColor(p.Orange).Add(color.Bold),
	}
	theme.OpenBracket = theme.InputBracket.Sprint("[")
	theme.CloseBracket = theme.InputBracket.Sprint("]")
	theme.Pipe = theme.LightPurpleBold.Sprint("|")
	theme.Colon = theme.PinkBold.Sprint(":")
	theme.Tilde = theme.YellowBold.Sprint("~")
	return theme
}

// FormatRarity returns a themed styled badge for an enemy rarity tier.
func (t *Theme) FormatRarity(r enemy.Rarity) string {
	switch r {
	case enemy.RarityMythic:
		return t.RarityMythic.Sprint("★ Mythic")
	case enemy.RarityRare:
		return t.RarityRare.Sprint("Rare")
	case enemy.RarityUncommon:
		return t.RarityUncommon.Sprint("Uncommon")
	case enemy.RarityCommon:
		return t.RarityCommon.Sprint("Common")
	default:
		return t.Hint.Sprint(string(r))
	}
}

// FormatThemeMenu returns a formatted string block for the theme switcher menu.
func (t *Theme) FormatThemeMenu(version string, termWidth int, statusMsg string, activeTheme string, pSnap player.Snapshot) string {
	keys := []string{"1-8", "C", "Esc", "qa"}
	labels := []string{"Select", "Cycle", "Back", "Quit"}

	var sb LineBuilder

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	sb.WriteLine(t.formatRainbowHeader("Color Themes", termWidth))

	activeNorm := NormalizeThemeName(activeTheme)
	themes := AvailableThemes()

	type themeRow struct {
		titleLine string
		descLine  string
	}
	var rows []themeRow
	maxWidth := 0

	for i, name := range themes {
		keyBadge := t.OpenBracket + t.ID.Sprintf("%d", i+1) + t.CloseBracket
		dispName := padRight(ThemeDisplayName(name), 12)
		swatch := t.OpenBracket + ThemeSwatch(name) + t.CloseBracket

		activeIndicator := ""
		if name == activeNorm {
			activeIndicator = "  " + t.Success.Sprint("● ACTIVE")
		}

		titleLine := fmt.Sprintf("%s %s %s%s", keyBadge, t.TextBold.Sprint(dispName), swatch, activeIndicator)
		descLine := "    " + t.Hint.Sprint(ThemeDescription(name))

		w1 := renderer.VisibleLen(titleLine)
		w2 := renderer.VisibleLen(descLine)
		if w1 > maxWidth {
			maxWidth = w1
		}
		if w2 > maxWidth {
			maxWidth = w2
		}

		rows = append(rows, themeRow{titleLine: titleLine, descLine: descLine})
	}

	leftPaddingLen := max(0, (termWidth-maxWidth)/2)
	leftIndent := strings.Repeat(" ", leftPaddingLen)

	for _, r := range rows {
		sb.WriteLine(leftIndent + r.titleLine)
		sb.WriteLine(leftIndent + r.descLine)
	}

	// Live theme preview
	sampleTitle := t.AltTextBold.Sprint("Sample Preview: ")
	sampleBadges := strings.Join([]string{
		t.OpenBracket + t.TextBold.Sprint("UI Text") + t.CloseBracket,
		t.OpenBracket + t.Combat.Sprint("142 Dmg") + t.CloseBracket,
		t.OpenBracket + t.SilverBold.Sprint("🪙 50 Silver") + t.CloseBracket,
		t.OpenBracket + t.Success.Sprint("Victory!") + t.CloseBracket,
		t.OpenBracket + t.Error.Sprint("Defeat") + t.CloseBracket,
	}, " ")
	sb.WriteLine(t.formatTextCenter(sampleTitle+sampleBadges, termWidth))

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Enter 1-8 to choose theme, [C] to cycle, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
