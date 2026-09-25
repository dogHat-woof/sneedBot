package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"sneeder/pkg/bootstrap"
	"sneeder/pkg/logger"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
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
	// input channel, might need to push down to ui package
	InputChan chan string
}

func (nf *Sneed) createPlayer(name string) {
	nf.Player = player.NewPlayer(name)
}

func startGame(debugMode bool) (*Sneed, func()) {
	// Resolve Base Path
	basePath := os.Getenv("NFSNEED")
	if basePath == "" {
		basePath = "./"
	}
	//	_ = os.MkdirAll(filepath.Join(basePath, "saves"), 0o755)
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
	// Init Theme
	nf.Theme = ui.NewTheme("pastel")

	// Load Player
	nf.createPlayer("四川简州猫")

	return nf, func() {
		_ = logRes.Closer()
	}
}

var (
	Version     = "dev"
	versionFlag = flag.Bool("version", false, "Print version and exit.")    // version flag
	debugFlag   = flag.Bool("debug", false, "Enable debug logging to file") // debug logging flag
)

func main() {
	flag.Parse()
	if *versionFlag {
		fmt.Printf("sneedBot Version: %s\n", Version)
		os.Exit(0)
	}

	fmt.Println("nfSNEED initializing...")
	// Start Game

	nf, cleanupLog := startGame(*debugFlag)
	defer cleanupLog()
	nf.gameCacheTest()
	nf.playerCacheTest()

	// Enter TUI mode
	cleanupTUI := nf.Renderer.EnterTUIMode()
	defer cleanupTUI()

	// Game context for input worker
	appCtx, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()
	nf.startInputWorker(appCtx)

	for {
		nf.Renderer.ClearScreen()
		nf.Renderer.ShowCursor()

		// Character Select
		quitWholeGame := nf.renderCharacterSelectionMenu()
		if quitWholeGame {
			break
		}
	}
	fmt.Println("All systems stopped cleanly. Player autosaved.")
}
