// Package ui provides ANSI color theming, styled layout building, responsive badge packing,
// and menu formatters for the sneedBot terminal user interface.
package ui

import (
	"strings"

	"github.com/fatih/color"
)

// Theme holds all of the fatih color themes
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
	MaxHP      *color.Color
	Interval   *color.Color
	HitChance  *color.Color
	CritChance *color.Color
	CritDamage *color.Color
	LifeSteal  *color.Color
	DoubleHit  *color.Color
	XP         *color.Color
	Silver     *color.Color
	Loot       *color.Color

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
	MaxHPBold      *color.Color
	IntervalBold   *color.Color
	HitChanceBold  *color.Color
	CritChanceBold *color.Color
	CritDamageBold *color.Color
	LifeStealBold  *color.Color
	DoubleHitBold  *color.Color
	XPBold         *color.Color
	SilverBold     *color.Color
	LootBold       *color.Color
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
	Monster     *color.Color
	MonsterBold *color.Color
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
	// Rarities
	RarityCommon   *color.Color
	RarityUncommon *color.Color
	RarityRare     *color.Color
	RarityEpic     *color.Color
	RarityMythic   *color.Color
}

// Palette holds the integers for creating different color schemes
type Palette struct {
	Blue        []int
	LightBlue   []int
	DarkBlue    []int
	Green       []int
	LightGreen  []int
	Purple      []int
	LightPurple []int
	Pink        []int
	LightPink   []int
	Orange      []int
	LightOrange []int
	White       []int
	Grey        []int
	Red         []int
	LightRed    []int
	Lavender    []int
	Yellow      []int
	LightYellow []int
	Gold        []int
	Olive       []int
	Brown       []int
}

var PastelPalette = Palette{
	Blue:        []int{140, 191, 197},
	LightBlue:   []int{185, 221, 241},
	DarkBlue:    []int{9, 84, 139},
	Green:       []int{129, 212, 171},
	LightGreen:  []int{185, 224, 193},
	Purple:      []int{188, 187, 229},
	LightPurple: []int{189, 161, 197},
	Pink:        []int{231, 182, 209},
	LightPink:   []int{250, 218, 235},
	Orange:      []int{255, 174, 137},
	LightOrange: []int{254, 206, 151},
	White:       []int{253, 251, 253},
	Grey:        []int{148, 148, 148},
	Red:         []int{229, 149, 146},
	LightRed:    []int{252, 203, 189},
	Lavender:    []int{184, 176, 224},
	Yellow:      []int{252, 205, 76},
	LightYellow: []int{255, 237, 172},
	Gold:        []int{241, 192, 51},
	Olive:       []int{172, 180, 99},
	Brown:       []int{206, 192, 149},
}

var NeonPalette = Palette{
	Blue:        []int{66, 171, 188},
	LightBlue:   []int{232, 245, 254},
	DarkBlue:    []int{2, 95, 162},
	Green:       []int{91, 171, 78},
	LightGreen:  []int{208, 239, 79},
	Purple:      []int{129, 113, 250},
	LightPurple: []int{212, 196, 247},
	Pink:        []int{251, 175, 217},
	LightPink:   []int{254, 191, 176},
	Orange:      []int{255, 143, 83},
	LightOrange: []int{251, 115, 36},
	White:       []int{253, 244, 225},
	Grey:        []int{196, 196, 196},
	Red:         []int{208, 58, 66},
	LightRed:    []int{253, 125, 121},
	Lavender:    []int{139, 122, 240},
	Yellow:      []int{244, 227, 23},
	LightYellow: []int{242, 227, 140},
	Gold:        []int{235, 200, 34},
	Olive:       []int{100, 125, 25},
	Brown:       []int{122, 39, 30},
}

// NewTheme constructs a UITheme based on the theme name ("neon", "pastel", etc.)
func NewTheme(name string) *Theme {
	themeName := strings.ToLower(name)
	var palette Palette

	switch themeName {
	case "neon":
		palette = NeonPalette
	default:
		themeName = "pastel" // Normalize default fallback
		palette = PastelPalette
	}

	return setThemes(themeName, palette)
}

// setThemes accepts a palette then builds the colors and returns a populated UITheme
func setThemes(name string, p Palette) *Theme {
	// color grabber
	getColor := func(rgb []int) *color.Color {
		return color.RGB(rgb[0], rgb[1], rgb[2])
	}

	theme := &Theme{
		Name: name,
		// raw colors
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
		Grey:            getColor(p.Grey),
		GreyBold:        getColor(p.Grey).Add(color.Bold),
		Red:             getColor(p.Red),
		RedBold:         getColor(p.Red).Add(color.Bold),
		LightRed:        getColor(p.LightRed),
		LightRedBold:    getColor(p.LightRed).Add(color.Bold),
		Lavender:        getColor(p.Lavender),
		LavenderBold:    getColor(p.Lavender).Add(color.Bold),
		Yellow:          getColor(p.Yellow),
		YellowBold:      getColor(p.Yellow).Add(color.Bold),
		LightYellow:     getColor(p.LightYellow),
		LightYellowBold: getColor(p.LightYellow).Add(color.Bold),
		Gold:            getColor(p.Gold),
		GoldBold:        getColor(p.Gold).Add(color.Bold),
		Olive:           getColor(p.Olive),
		OliveBold:       getColor(p.Olive).Add(color.Bold),
		Brown:           getColor(p.Brown),
		BrownBold:       getColor(p.Brown).Add(color.Bold),
		// raw stats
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
		// combat stats
		MinHit:         getColor(p.LightBlue),
		MinHitBold:     getColor(p.LightBlue).Add(color.Bold),
		MaxHit:         getColor(p.LightBlue),
		MaxHitBold:     getColor(p.LightBlue).Add(color.Bold),
		Heal:           getColor(p.Yellow),
		HealBold:       getColor(p.Yellow).Add(color.Bold),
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
		LifeSteal:      getColor(p.Lavender),
		LifeStealBold:  getColor(p.Lavender).Add(color.Bold),
		DoubleHit:      getColor(p.Orange),
		DoubleHitBold:  getColor(p.Orange).Add(color.Bold),
		// explore stats
		XP:         getColor(p.White),
		XPBold:     getColor(p.White).Add(color.Bold),
		Silver:     getColor(p.Gold),
		SilverBold: getColor(p.Gold).Add(color.Bold),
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
		Monster:     getColor(p.Red),
		MonsterBold: getColor(p.Red).Add(color.Bold),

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
