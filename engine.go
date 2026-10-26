// engine.go is the application entrypoint for sneedBot, handling CLI flags,
// runtime service bootstrapping, logging setup, and root lifecycle orchestration.

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"sneeder/pkg/bootstrap"
	"sneeder/pkg/game"
	"sneeder/pkg/logger"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/sand"
	"sneeder/pkg/save"
	"sneeder/pkg/ui"
)

// place holder
// 四川简州猫

type Sneed struct {
	Logger *slog.Logger
	Cache  *bootstrap.GameData
	Player *player.Player

	// System / IO
	Renderer *renderer.TerminalRenderer
	Theme    *ui.Theme
	Manager  *game.Manager
	Save     *save.Manager
	Sand     *sand.Simulation

	InputChan chan string

	// Two-stroke quit state
	pendingQuit     bool
	pendingQuitTime time.Time
	inputBuffer     string

	// Active file locks
	activeSlotLock *save.FileLock
	instanceLock   *save.FileLock

	// Long-lived context for background routines (combat, regen, autosave)
	gameCtx    context.Context
	gameCancel context.CancelFunc
}

func (nf *Sneed) setInputBuffer(buf string) {
	nf.inputBuffer = buf
	if nf.Theme != nil {
		nf.Theme.InputBuffer = buf
	}
}

func (nf *Sneed) setTheme(themeName string) {
	nf.Theme = ui.NewTheme(themeName)
	if nf.Sand != nil {
		nf.Theme.SandSim = nf.Sand
	}
	if nf.Cache != nil && nf.Cache.Enemies != nil {
		nf.Theme.EnemyCache = nf.Cache.Enemies
	}
	if nf.Save != nil {
		nf.Theme.SaveDir = nf.Save.SaveDir
	}
}

func (nf *Sneed) clearInputBuffer() {
	nf.inputBuffer = ""
	if nf.Theme != nil {
		nf.Theme.InputBuffer = ""
	}
}

func (nf *Sneed) stopGame() {
	if nf.gameCancel != nil {
		nf.gameCancel()
		nf.Manager.Wait() // Wait for routines to finish saving and exiting
		nf.gameCancel = nil
	}
	if nf.activeSlotLock != nil {
		_ = nf.activeSlotLock.Close()
		nf.activeSlotLock = nil
	}
}

func (nf *Sneed) createPlayer(name string) {
	nf.Player = player.NewPlayer(name)
	if nf.Cache != nil {
		if nf.Cache.Pets != nil {
			nf.Player.SetPetCache(nf.Cache.Pets)
		}
		if nf.Cache.Sorceries != nil {
			nf.Player.SetSorceryCache(nf.Cache.Sorceries)
		}
	}
}

func startGame(debugMode bool, themeName string, cliSaveDir ...string) (*Sneed, func()) {
	var targetSaveDir string
	if len(cliSaveDir) > 0 {
		targetSaveDir = cliSaveDir[0]
	}

	// Resolve Save Directory (hierarchy: CLI flag -> SNEEDBOT/NFSNEED env -> saved AppConfig -> first-start prompt)
	saveDir, err := save.ResolveSaveDir(targetSaveDir, os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed resolving save directory: %v\n", err)
		os.Exit(1)
	}

	// Resolve Base Path
	basePath := os.Getenv("SNEEDBOT")
	if basePath == "" {
		basePath = os.Getenv("NFSNEED")
	}
	if basePath == "" {
		basePath = "./"
	}

	// Setup Logger Package
	logRes, err := logger.Setup(logger.Config{
		DebugMode: debugMode,
		BasePath:  basePath,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	nf := &Sneed{Logger: logRes.Logger}
	nf.Logger.Info(fmt.Sprintf("== Starting SneedBot engine at %s ==", time.Now().Format("2006-01-02 15:04:05")), "debug", debugMode)

	// Setup Cache
	cache, err := bootstrap.InitGameData()
	if err != nil {
		log.Fatalf("Fatal startup error: %v", err)
	}
	nf.Cache = cache

	// Init Renderer
	nf.Renderer = renderer.NewTerminalRenderer()
	if emojiWidthFlag != nil && *emojiWidthFlag > 0 {
		renderer.SetEmojiWidth(*emojiWidthFlag)
	} else {
		renderer.SetEmojiWidth(renderer.DetectDefaultEmojiWidth())
	}
	// Init Sand Simulation
	nf.Sand = sand.NewSimulation(72, 16)
	// Init Save Manager
	nf.Save = save.NewManager(saveDir)
	// Init Theme
	nf.setTheme(themeName)

	// Load Player
	nf.createPlayer("四川简州猫")

	return nf, func() {
		_ = logRes.Closer()
	}
}

var (
	Version           = "dev"
	versionFlag       = flag.Bool("version", false, "Print version and exit.")                                                   // version flag
	debugFlag         = flag.Bool("debug", false, "Enable debug logging to file")                                               // debug logging flag
	themeFlag         = flag.String("theme", "pastel", "UI color theme (pastel, neon, catppuccin, tokyonight)")                 // UI color theme flag
	emojiWidthFlag    = flag.Int("emoji-width", 0, "Emoji cell width: 0 (auto-detect), 1 (compact/IDE), 2 (standard terminal)") // Emoji cell width
	multiInstanceFlag = flag.Bool("multi-instance", false, "Allow running multiple sneedBot instances concurrently")             // multi-instance flag
	saveDirFlag       = flag.String("save-dir", "", "Target directory path for character save files (overrides environment and config)")
)

func init() {
	flag.StringVar(saveDirFlag, "s", "", "Shorthand for -save-dir")
}

func main() {
	flag.Parse()
	if *versionFlag {
		fmt.Printf("sneedBot Version: %s\n", Version)
		os.Exit(0)
	}

	fmt.Println("sneedBot initializing...")
	// Start Game

	nf, cleanupLog := startGame(*debugFlag, *themeFlag, *saveDirFlag)
	defer cleanupLog()
	defer nf.stopGame()

	// Single-instance protection: prevent multiple terminal instances in same directory
	if !*multiInstanceFlag {
		instLock, err := nf.Save.LockInstance()
		if err != nil {
			if lockErr, ok := errors.AsType[*save.LockError](err); ok {
				fmt.Fprintf(os.Stderr, "\n[ERROR] sneedBot is already running in this directory (PID %d).\n"+
					"Running multiple instances simultaneously can cause save data conflicts and corruption.\n\n"+
					"Options:\n"+
					"  - Switch to the already running terminal window or close process %d.\n"+
					"  - Or pass --multi-instance to launch anyway with per-slot locking protection.\n\n", lockErr.PID, lockErr.PID)
				os.Exit(1)
			}
			fmt.Fprintf(os.Stderr, "Warning: failed acquiring instance lock: %v\n", err)
		}
		if instLock != nil {
			defer func() { _ = instLock.Close() }()
			nf.instanceLock = instLock
		}
	}

	if *debugFlag {
		snap := nf.Player.Snapshot()
		nf.Logger.Debug("Character snapshot initialized", "base", snap.BaseStats, "combat", snap.CombatStats)
		nf.Logger.Debug("Enemies loaded into cache", "count", len(nf.Cache.Enemies.All()))
	}

	// Enter TUI mode
	cleanupTUI := nf.Renderer.EnterTUIMode()
	defer cleanupTUI()

	// Game context for input worker
	appCtx, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()
	nf.startInputWorker(appCtx)

	for {
		nf.Renderer.ClearScreen()
		nf.Renderer.HideCursor()

		// Character Select
		quitWholeGame := nf.renderCharacterSelectionMenu()
		if quitWholeGame {
			break
		}
	}
	nf.stopGame()
	fmt.Println("All systems stopped cleanly. Player autosaved.")
}
