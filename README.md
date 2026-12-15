<!-- sneedware:header -->
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="assets/logo-light.svg">
    <img alt="sneedBot" src="assets/logo-dark.svg" width="112">
  </picture>
</p>

<h1 align="center">sneedBot</h1>
<!-- /sneedware:header -->

[![Go](https://img.shields.io/badge/Go-1.27.3+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**sneedBot** is a terminal idle game that features endless loops, tons of upgrades, pets, achievements, and much more. Watch battles unfold in customizable block displays and visual modes. Leave it running in the background and come back during breaks to spend loot and see just how powerful you can get.

---

## About sneedBot

In 2024, I set out to learn Go. What started as a simple clicker script to automate other idle games evolved into a small `net/http` web UI for `yt-dlp`, and eventually turned into building **sneedBot**. The earliest version had no structs and stored everything in SQLite—which quickly taught me the limits of that approach and pushed me into goroutines, mutexes, thread safety, and atomic saves.

AI played a big part in that learning curve: trading code snippets back and forth helped me understand how everything worked under the hood through trial and error. This iteration grew out of that original design after a full review with Gemini models in Antigravity (`agy`), with the final pieces developed alongside Gemini.

---

## What's Inside

- **Hands-Off Background Combat**: Battles run continuously in your terminal even while you browse menus or step away, with automatic recovery and autosaving.
- **Deep Progression**: Push through new zones, invest loot into permanent stat upgrades, unlock and level up elemental magic, recruit battle companions, and chase long-term milestones and collections.
- **Customizable Terminal UI**: Rearrange modular display blocks, filter combat logs, pick from multiple color themes, switch visual modes, or watch battles play out in a live waveform visualizer.
- **Built for the Terminal**: Runs smoothly in any ANSI-capable terminal with keyboard and mouse support—plus a quick disguise mode if you want it to blend in.

---

## Getting Started

### Option 1: Download a Prebuilt Binary

Grab the latest binary for your OS from the [Releases](https://github.com/dogHat-woof/sneedBot/releases/latest) page, then run it in any terminal with ANSI color support.

On macOS/Linux, mark it executable first:

```bash
chmod +x sneedBot-*
./sneedBot-*
```

### Option 2: Build from Source

Requires **Go 1.27.3+** and a terminal with ANSI color support (macOS Terminal, iTerm2, Linux terminal, Windows Terminal, etc.).

```bash
git clone https://github.com/dogHat-woof/sneedBot.git
cd sneedBot

# Build and run with Make
make run
```

Or build directly with Go:

```bash
go build -o bin/sneedBot .
./bin/sneedBot
```

### Optional Flags

```bash
./bin/sneedBot -theme gruvbox
./bin/sneedBot -save-dir ~/my-sneed-saves
```

### Playing

1. Create or select a character slot from the start screen.
2. Combat starts automatically—leave it running and check back whenever you want to spend loot or explore new areas.
3. Press **`H`** (or **`?`**) at any time for the in-game help guide and controls, and **`Esc`** to return to the main battle view.

---

For full technical documentation, project structure, and detailed game mechanics *(spoilers)*, see [docs/REFERENCE.md](docs/REFERENCE.md).

<!-- sneedware:footer -->
---

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/sneedware-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="assets/sneedware-light.svg">
    <img alt="sneedware" src="assets/sneedware-dark.svg" width="56">
  </picture>
  <br>
  <sub>sneedware</sub>
</p>
<!-- /sneedware:footer -->
