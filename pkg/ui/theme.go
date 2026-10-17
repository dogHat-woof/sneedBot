// Package ui provides ANSI color theming, styled layout building, responsive badge packing,
// and menu formatters for the sneedBot terminal user interface.
package ui

import (
	"fmt"
	"strings"

	"github.com/fatih/color"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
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
	Pet         *color.Color
	PetBold     *color.Color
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
	InputBuffer  string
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
	Blue:        []int{135, 196, 210},
	LightBlue:   []int{182, 224, 246},
	DarkBlue:    []int{58, 102, 140},
	Green:       []int{138, 218, 178},
	LightGreen:  []int{190, 235, 200},
	Purple:      []int{185, 176, 232},
	LightPurple: []int{214, 188, 230},
	Pink:        []int{242, 178, 209},
	LightPink:   []int{252, 216, 233},
	Orange:      []int{255, 175, 136},
	LightOrange: []int{255, 212, 166},
	White:       []int{250, 248, 252},
	Grey:        []int{160, 168, 182},
	Red:         []int{238, 142, 148},
	LightRed:    []int{252, 198, 196},
	Lavender:    []int{196, 186, 238},
	Yellow:      []int{253, 224, 126},
	LightYellow: []int{255, 241, 182},
	Gold:        []int{243, 206, 114},
	Olive:       []int{168, 196, 138},
	Brown:       []int{204, 176, 150},
}

var NeonPalette = Palette{
	Blue:        []int{0, 229, 255},
	LightBlue:   []int{130, 245, 255},
	DarkBlue:    []int{18, 52, 168},
	Green:       []int{57, 255, 20},
	LightGreen:  []int{166, 255, 77},
	Purple:      []int{184, 75, 255},
	LightPurple: []int{224, 155, 255},
	Pink:        []int{255, 42, 181},
	LightPink:   []int{255, 138, 222},
	Orange:      []int{255, 110, 0},
	LightOrange: []int{255, 168, 50},
	White:       []int{245, 255, 255},
	Grey:        []int{130, 145, 170},
	Red:         []int{255, 30, 86},
	LightRed:    []int{255, 95, 135},
	Lavender:    []int{168, 140, 255},
	Yellow:      []int{255, 240, 31},
	LightYellow: []int{255, 252, 120},
	Gold:        []int{255, 214, 10},
	Olive:       []int{185, 245, 30},
	Brown:       []int{195, 88, 45},
}

var CatppuccinPalette = Palette{
	Blue:        []int{116, 199, 236}, // Sapphire (#74c7ec)
	LightBlue:   []int{137, 220, 235}, // Sky (#89dceb)
	DarkBlue:    []int{30, 30, 46},    // Base (#1e1e2e)
	Green:       []int{166, 227, 161}, // Green (#a6e3a1)
	LightGreen:  []int{148, 226, 213}, // Teal (#94e2d5)
	Purple:      []int{203, 166, 247}, // Mauve (#cba6f7)
	LightPurple: []int{245, 224, 220}, // Rosewater (#f5e0dc)
	Pink:        []int{245, 194, 231}, // Pink (#f5c2e7)
	LightPink:   []int{242, 205, 205}, // Flamingo (#f2cdcd)
	Orange:      []int{250, 179, 135}, // Peach (#fab387)
	LightOrange: []int{252, 205, 172},
	White:       []int{205, 214, 244}, // Text (#cdd6f4)
	Grey:        []int{147, 153, 178}, // Overlay2 (#9399b2)
	Red:         []int{243, 139, 168}, // Red (#f38ba8)
	LightRed:    []int{235, 160, 172}, // Maroon (#eba0ac)
	Lavender:    []int{180, 190, 254}, // Lavender (#b4befe)
	Yellow:      []int{249, 226, 175}, // Yellow (#f9e2af)
	LightYellow: []int{253, 239, 205},
	Gold:        []int{245, 210, 135},
	Olive:       []int{178, 215, 155},
	Brown:       []int{180, 142, 125},
}

var TokyoNightPalette = Palette{
	Blue:        []int{122, 162, 247}, // Tokyo Blue (#7aa2f7)
	LightBlue:   []int{125, 207, 255}, // Tokyo Cyan (#7dcfff)
	DarkBlue:    []int{36, 40, 59},    // Tokyo Dark (#24283b)
	Green:       []int{158, 206, 106}, // Tokyo Green (#9ece6a)
	LightGreen:  []int{115, 218, 202}, // Tokyo Teal (#73daca)
	Purple:      []int{187, 154, 247}, // Tokyo Magenta (#bb9af7)
	LightPurple: []int{214, 185, 255},
	Pink:        []int{247, 118, 142}, // Tokyo Red/Pink (#f7768e)
	LightPink:   []int{255, 165, 185},
	Orange:      []int{255, 158, 100}, // Tokyo Orange (#ff9e64)
	LightOrange: []int{255, 188, 140},
	White:       []int{192, 202, 245}, // Tokyo Text (#c0caf5)
	Grey:        []int{120, 130, 175}, // Tokyo Slate (#7882af)
	Red:         []int{247, 118, 142}, // Tokyo Red (#f7768e)
	LightRed:    []int{255, 138, 160},
	Lavender:    []int{180, 165, 245},
	Yellow:      []int{224, 175, 104}, // Tokyo Yellow (#e0af68)
	LightYellow: []int{245, 210, 145},
	Gold:        []int{224, 175, 80},
	Olive:       []int{155, 188, 115},
	Brown:       []int{165, 120, 95},
}

// AvailableThemes returns the slice of all supported theme names in display order.
func AvailableThemes() []string {
	return []string{"pastel", "neon", "catppuccin", "tokyonight"}
}

// NextTheme returns the theme following current in cyclic order.
func NextTheme(current string) string {
	themes := AvailableThemes()
	norm := NormalizeThemeName(current)
	for i, t := range themes {
		if t == norm {
			return themes[(i+1)%len(themes)]
		}
	}
	return themes[0]
}

// NormalizeThemeName maps user input and aliases to standard theme identifiers.
func NormalizeThemeName(name string) string {
	switch strings.ToLower(strings.TrimSpace(strings.ReplaceAll(name, "-", ""))) {
	case "neon":
		return "neon"
	case "catppuccin", "mocha", "catppuccinmocha":
		return "catppuccin"
	case "tokyonight", "tokyo":
		return "tokyonight"
	default:
		return "pastel"
	}
}

// ThemeDisplayName returns the user-facing display name.
func ThemeDisplayName(name string) string {
	switch NormalizeThemeName(name) {
	case "neon":
		return "Neon"
	case "catppuccin":
		return "Catppuccin"
	case "tokyonight":
		return "Tokyo Night"
	default:
		return "Pastel"
	}
}

// ThemeDescription returns a brief aesthetic summary of the theme.
func ThemeDescription(name string) string {
	switch NormalizeThemeName(name) {
	case "neon":
		return "Vibrant high-contrast electric cyberpunk palette"
	case "catppuccin":
		return "Soothing pastel-mocha palette for night owls"
	case "tokyonight":
		return "Dark cyberpunk neon nocturne inspired by Tokyo"
	default:
		return "Soft, gentle candy tones with clean contrast"
	}
}

// ThemeSwatch returns a colored block swatch showcasing the theme's core colors.
func ThemeSwatch(name string) string {
	t := NewTheme(name)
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

// NewTheme constructs a UITheme based on the theme name ("pastel", "neon", "catppuccin", "tokyonight", etc.)
func NewTheme(name string) *Theme {
	themeName := NormalizeThemeName(name)
	var palette Palette

	switch themeName {
	case "neon":
		palette = NeonPalette
	case "catppuccin":
		palette = CatppuccinPalette
	case "tokyonight":
		palette = TokyoNightPalette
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
		Pet:         getColor(p.Green),
		PetBold:     getColor(p.Green).Add(color.Bold),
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
	keys := []string{"1-4", "C", "L", "U", "Z", "S", "P", "H", "Esc"}
	labels := []string{"Select", "Cycle", "Logs", "Upgrades", "Zones", "Stats", "Pets", "Help", "Back"}

	var sb LineBuilder

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	// Player Status Bar (if player initialized)
	if pSnap.Name != "" {
		sb.WriteString(t.FormatPlayerSummaryBlock(pSnap, termWidth))
		sb.WriteByte('\n')
	}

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
		sb.WriteByte('\n')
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
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Enter 1-4 to choose theme, [C] to cycle, [Esc] to return"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
