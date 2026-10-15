# sneedBot

[![Go Tests](https://img.shields.io/badge/Go-1.27.2+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**sneedBot** (formerly nfSNEED) is an asynchronous terminal idle and incremental companion game written natively in Go. Designed to run smoothly in a terminal split pane or background window, the game simulates fast-paced combat, resource accumulation, and permanent statistical progression with zero external runtime bloat.

```
                         _______       _   
                        | | ___ \     | |  
 ___ _ __   ___  ___  __| | |_/ / ___ | |_ 
/ __| '_ \ / _ \/ _ \/ _  | ___ \/ _ \| __|
\__ \ | | |  __/  __/ (_| | |_/ / (_) | |_ 
|___/_| |_|\___|\___|\__,_\____/ \___/ \__|
```

---

## Features

### ⚔️ Asynchronous Combat Engine
- **Non-Blocking Background Combat**: Combat encounters run on isolated goroutines using non-blocking buffered channels, keeping the simulation running even while you browse menus or idle.
- **Realistic Pacing & Early-Game Tension**: Characters start with a realistic 100 HP, 15 Hit, and a methodical 5.00s attack interval, allowing combat logs to trickle in at a deliberate, readable pace.
- **Dynamic Zone Monster Pooling**: Monsters are dynamically selected each encounter from the enemy pool of the player's active zone, supporting monsters belonging to multiple zones.
- **Lifesteal Abilities (Player & Monsters)**: Dynamic lifesteal enables both the player and specific monsters (e.g. Shadow Bat 25%, Sprout Treant 10%, Arena Champion 15%) to siphon health on landed attacks.
- **Double Hit Ability (Player & Monsters)**: Roll double strikes on successful landed attacks to immediately deliver a second independent attack roll within the same combat interval. Scaled via permanent upgrades (capped at 15.0% at Level 99) and featured on monsters (e.g. Dire Wolf 10%, Gladiator 10%, Arena Champion 15%). Visualized in logs with themed `⚔️ DOUBLE!` highlights.
- **Auto-Healer Recovery & Passive Regen**: On defeat, combat pauses while awaiting the Auto-Healer to revive the character before starting the next encounter, streaming live countdown progress every 5 seconds until revival. The Auto-Healer also passively restores health during combat.
- **Critical Strike System**: Roll critical hits based on `CritChance` and deal amplified damage scaled by `CritDamage`. Visualized in logs with themed `⚡ CRIT!` highlights.
- **Dynamic Action Pipeline**: Extensible handler pipeline supporting basic attacks, damage variance floors, accuracy checks, and lifesteal.
- **Data-Driven Seeds**: Monster templates (health, hit, interval, accuracy, crit stats, lifesteal, and loot drops) are embedded directly into the binary via JSON seeds.

### 🗺️ World Zones & Exploration
Enter the dedicated **Zones Menu** (`[Z]`) from the main menu to travel between unlocked regions:
- **Level-Gated Progression**: Zones require minimum character levels to unlock:
  - **Prospering Grounds** (Level 1+): Peaceful sun-drenched meadows and rolling pastures teeming with gentle critters.
  - **Whispering Grasslands** (Level 1+): Peaceful sunlit plains teeming with scouts and wild beasts.
  - **Dark Forest** (Level 3+): Overgrown ancient woodlands sheltered by thick shadowy canopies.
  - **Sunken Dungeon** (Level 5+): Subterranean stone crypts echoing with bats, slimes, and golems.
  - **Gladiator Arena** (Level 10+): Brutal proving grounds where seasoned warriors duel to the death.
  - **Cosmos Canyon** (Level 15+): Ancient stone canyons echoing under celestial starlight and spectral winds.
  - **Polar Desert** (Level 20+): Frozen dunes and glacial wastelands prowled by hardened apex predators.
  - **Coral Jungle** (Level 25+): Submerged labyrinth of calcified reefs and titan aquatic behemoths.
  - **Susurrous Cave** (Level 30+): Perilous subterranean sanctum whispering with forbidden arcane sorcery.
- **Zone Mastery Progression (Levels 1–99)**:
  - Slain monsters award dedicated zone XP equal to their base unbuffed XP drop.
  - As zones level up, they grant an increasing percentage buff to both player character XP and all currency drops (Iron, Silver, Gold).
  - Scales smoothly from +0.0% at Level 1, to +10.0% at Level 50, up to a maximum cap of +20.0% at Level 99.
  - Required XP scales smoothly where lower levels require modest XP and higher levels require significantly more.
  - Real-time progress (Mastery Level, Current / Required XP, and active Buff %) is visible on every zone card in the Zones Menu (`[Z]`) and tracked under Player Records in the Stats Menu (`[S]`).
  - Zone level ups emit celebratory combat log announcements (`🌟 ZONE LEVEL UP: <Zone> reached Level <N> (+X.X% XP & Resources)!`).
- **Active Zone Display & Transitions**: The active zone is displayed front and center on the Game Home dashboard and zone changes trigger announcement events (`Entering <Zone>...`) streamed in combat logs.
- **Weighted Monster Encounters**: Combat selects monsters based on their distinct spawn weights (rarity/appearance chance) within the active zone.

### 📜 Lifetime Statistics & Monster Bestiary
Enter the dedicated **Statistics & Bestiary Menu** (`[S]`) from the main menu to inspect persistent records:
- **Monster Bestiary (Tab 1)**:
  - Displays unlocked zones and all enemies residing within them along with defeat counts and monster combat profiles (HP, Hit, Interval, Lifesteal, Spawn Weight).
  - Undiscovered monsters in unlocked zones display as `???` until slain at least once, providing a rewarding completionist challenge.
  - Features real-time Bestiary completion rate tracking (`X / Y discovered (Z.Z%)`).
- **Player Progression Records (Tab 2)**:
  - Comprehensive lifetime career dossier displaying Current Level, XP to Next Level, Total XP Gained, Total Enemies Defeated, Total Times Fallen (Deaths), Total Upgrades Purchased, Bestiary Completion, and Total Playtime.
  - Detailed lifetime resource flow tracking for all four currencies (Total Gained vs. Total Spent for Iron, Silver, Gold, and Tickets).
- **Dynamic Terminal-Height-Aware Pagination**:
  - Automatically calculates line height and overhead to resize visible entries per page when the terminal window changes dimensions.
  - Smooth page navigation (`[N]` Next, `[P]` Previous) with live page indicators.
- **Permanent Save Persistence**:
  - Statistics are embedded into the character save structure and protected against tampering via salted HMAC-SHA256 checksums.

### 💰 Multi-Tiered Resource Economy
Defeating enemies and progressing levels awards four distinct currencies:
- ⛏️ **Iron**: Essential raw material gathered from early monsters for baseline upgrades.
- 🪙 **Silver**: Primary battle currency earned consistently across combat encounters.
- 👑 **Gold**: Valuable rare currency obtained from challenging elite foes (e.g. Gladiators).
- 🎟️ **Tickets**: Prestige tokens awarded upon player character level ups.

### 📈 Permanent Upgrades (Level 1–99)
Enter the dedicated **Upgrades Menu** (`[U]`) from the main menu to spend resources on permanent character enhancements:

| # | Upgrade | Base Stat | Scaling per Level | Cap |
|---|---------|-----------|-------------------|-----|
| **1** | **Max Health** | `100 HP` | `+15 HP` (instantly heals on purchase) | Lvl 99 |
| **2** | **Hit Damage** | `15 Atk` | `+2 Attack Power` | Lvl 99 |
| **3** | **Hit Chance** | `75.0%` | `+0.25%` Accuracy | Lvl 99 |
| **4** | **Attack Speed** | `5.00s` | `-50ms` Attack Interval (min `50ms`) | Lvl 99 |
| **5** | **Crit Chance** | `0.0%` | `+0.5%` Critical Chance | Lvl 99 |
| **6** | **Crit Damage** | `+20%` | `+1.0%` Critical Bonus Damage | Lvl 99 |
| **7** | **Auto-Healer** | `60s int / 1.0% heal` | `-500ms` Interval, `+0.1%` Heal | Lvl 99 |
| **8** | **Lifesteal** | `0.0%` | `+1.0%` Lifesteal Rate | Lvl 99 |
| **9** | **Double Hit** | `0.0%` | `+0.15%` Double Hit Chance | Lvl 99 (15.0% cap) |

#### Tiered Companion Cost Curve
Costs scale organically across 5 idle progression tiers:
- **Tier 1 (Lvl 0–9)**: Pure Iron curve (`5` to `194` Iron).
- **Tier 2 (Lvl 10–24)**: High Iron + initial Silver (`238` Iron, `5` Silver $\to$ `1,400` Iron, `33` Silver).
- **Tier 3 (Lvl 25–49)**: Heavy Iron + scaling Silver (`1,565` Iron, `50` Silver $\to$ `6,125` Iron, `1,490` Silver).
- **Tier 4 (Lvl 50–74)**: Silver-dominant + Gold required (`7,100` Iron, `1,654` Silver, `1` Gold $\dots$).
- **Tier 5 (Lvl 75–98)**: Endgame Prestige (`10,150` Iron, `6,160` Silver, `10` Gold, `1` Ticket $\dots$).

### 🐾 Pet Companion System
Enter the dedicated **Pet Companions Menu** (`[P]`) from any screen to manage and equip combat battle companions:
- **Autonomous Battle Attacks**: Equipped pets fight alongside the player on their own independent attack ticker with weaker strikes and longer attack intervals. Pets do not attack while the player is defeated/downed.
- **Companion Progression (Levels 1–99)**: Defeating enemies awards companion XP to the equipped pet alongside the player. Leveling up increases pet attack damage (`HitPerLevel`), emitting celebratory combat announcements (`🐾 PET LEVEL UP: <Pet> reached Level <N>!`).
- **Passive Hero Buffs**: Equipping a pet companion dynamically confers passive bonuses directly to player stats (e.g. Accuracy, Critical Strike Chance, Critical Damage, and Double Hit Chance).
- **Single Pet Loadout**: Exactly one pet can be equipped at a time. Switching companions automatically swaps the active pet and recalculates passive bonuses dynamically without stat drift.
- **Bestiary Completion Unlock Ladder**:
  - 🐭 **Trusty Mouse** (0% Bestiary - Default Unlocked): A faithful little companion with a slow, weak attack (12.0s interval) and no passive buffs.
  - 🦇 **Friendly Bat** (20% Bestiary): Rapid accuracy enhancer providing **+5.0% Hit Chance**.
  - 🦔 **Rumble Rodent** (40% Bestiary): Heavy-footed fighter granting **+5.0% Crit Chance**.
  - 🦅 **Regal Hawk** (60% Bestiary): Noble raptor granting **+5.0% Double Hit Chance**.
  - 🐍 **Black Snake** (80% Bestiary): Venomous serpent granting **+5 Attack Power, +5.0% Hit Chance, and +5.0% Crit Chance**.
  - 🐺 **Loyal Wolf** (100% Bestiary): The ultimate battle companion granting **+10 Attack Power, +5.0% Hit Chance, +5.0% Crit Chance, +15.0% Crit Damage, and +5.0% Double Hit Chance**.
- **Equip / Unequip Hotkeys**: Press `1`–`6` to equip or toggle a companion, or `0` to unequip back to solo combat.

### 🖥️ Custom Terminal UI & Renderer
- **Universal Flat Navigation**: Seamless single-keystroke navigation between all views without backing out into a main menu. Players are immediately dropped into the live Log Viewer upon starting/loading, and can navigate directly between Logs (`[L]`), Upgrades (`[U]`), Zones (`[Z]`), Stats (`[S]`), Pets (`[P]`), Themes (`[C]`), Help (`[H]`), and Covert Top (`[T]`).
- **Interactive Help Guide (`[H]`)**: In-game guide explaining hotkey shortcuts, universal navigation, and the core incremental gameplay loop (fighting, upgrading, traveling to new zones, and repeating).
- **Raw Mode Input**: Single-keystroke responsiveness without waiting for Enter (`1`-`9` for upgrades, `L` for logs, `U` for upgrades, `Z` for zones, `S` for stats, `C` for themes, `H` for help, `Esc` to return to logs, `qa` or sequential `q` then `a` to save & quit).
- **Differential Screen Renderer**: Compares frame buffers and redraws only modified lines via ANSI escape sequences (`\033[H`, `\033[K`), eliminating terminal flicker.
- **Responsive Status & Currency Bar**:
  - Dynamically packs character stats (Level, HP, XP to next level) and resource badges into balanced rows.
  - Automatically wraps badges onto additional centered lines in narrow terminals (e.g. 80-column or split panes) without cutting off text.
  - Reusable across **Game Home**, **Upgrades Menu**, **Zones Menu**, **Theme Menu**, **Help Menu**, and the **Log Viewer**.
- **Themed Color Palettes & Live Switcher**:
  - Four distinct 21-color palettes: **Pastel** (soft, gentle candy tones), **Neon** (vibrant high-voltage electric cyberpunk), **Catppuccin** (soothing pastel-mocha night-owl palette), and **Tokyo Night** (cyberpunk Tokyo neon nocturne).
  - Dedicated interactive **Color Themes Menu** (`[C]`) with real-time color swatch preview bars and immediate visual palette application.
  - Hotkey cycling via `C` / `Tab` across title and theme screens.
  - Per-character save persistence and CLI flag configurability (`-theme <name>`).
- **Live Streamed Log Viewer**: Connects directly to the game's in-memory ring buffer to stream live combat ticks, heals, and victory outcomes.

### 💾 Safe Atomic Persistence & Tamper Protection
- **3 Independent Save Slots**: Character creation, slot previews, and character deletion.
- **Zero-Corruption Atomic Writes**: Writes through temporary files (`.tmp` $\to$ `.bak` $\to$ `.json`) with clean shutdown hooks.
- **Tamper-Evident HMAC Checksums**: Protects save files against manual text edits (altering gold, silver, levels, or stats) using salted HMAC-SHA256 verification on load and scan.
- **Background Autosave**: Automatically persists character state and accumulated playtime every 5 seconds.

---

## Project Structure

```
sneedBot/
├── engine.go               # App initialization and lifecycle orchestration
├── ui.go                   # TUI state machine, menu loops, and input worker
├── main_test.go            # Root package test suite
├── Makefile                # Build, test, and cross-compilation targets
├── resources/
│   ├── resources.go        # Embedded filesystem for static seeds
│   ├── resources_test.go   # Embedded FS verification tests
│   └── seeds/
│       ├── enemy.json      # Monster definitions, loot drops, and stats
│       └── pet.json        # Pet companion templates, attack speeds, and buffs
└── pkg/
    ├── bootstrap/          # Seed caching and registry initialization
    ├── combat/             # Combat session, action pipeline, and damage math
    ├── enemy/              # Immutable enemy templates and runtime instances
    ├── game/               # Background managers (auto-combat, auto-save, regen, logs)
    ├── logger/             # Lightweight slog wrapper
    ├── pet/                # Pet models, cache, progression curves, and snapshots
    ├── player/             # Thread-safe Player actor, upgrades, and progression curves
    ├── renderer/           # Double-buffered differential terminal rendering
    ├── save/               # Atomic slot persistence, backup, and peek scanning
    ├── ui/                 # Menus, responsive badge wrapping, and theme formatting
    └── zone/               # Game world zones and identifiers
```

---

## Building & Running

### Requirements
- **Go 1.27.2+** (utilizes standard library `math/rand/v2`)
- A terminal supporting ANSI escape sequences (macOS Terminal / iTerm2, Linux Terminal, Windows Terminal)

### Build Commands

```bash
# Build binary for current operating system (output: bin/sneedBot)
make build

# Build and run the game directly
make run

# Clean build artifacts and run afresh
make clean-run

# Run with flags via ARGS or directly
make run ARGS="-theme tokyonight"
make run ARGS="-debug"
./bin/sneedBot -theme catppuccin
```

### Running Tests
The codebase is 100% covered with thread-safety and race condition checks:

```bash
# Run all unit tests
make test

# Run all unit tests with Go race detection
make test-race
```

### Cross-Compilation
```bash
# Compile binaries for Linux, Windows, and macOS simultaneously
make build-all
```

---

## Keyboard Controls

| Screen | Key | Action |
|--------|-----|--------|
| **Character Select** | `1` - `3` | Select or create character slot |
| | `D` | Delete a save slot |
| | `C` / `Tab` | Cycle UI color theme |
| | `qa` / `q` then `a` | Quit game (single `q` prompts confirmation) |
| **Universal Navigation** | `L` | Switch to Live Combat Log Viewer |
| | `U` | Switch to Permanent Upgrades Menu |
| | `Z` | Switch to World Zones Menu |
| | `S` | Switch to Lifetime Statistics & Bestiary |
| | `P` | Switch to Pet Companions Menu |
| | `C` | Switch to Color Themes Menu |
| | `H` / `?` | Open Game Guide & Navigation Help |
| | `T` | Toggle Covert Top Disguise |
| | `Esc` | Return to Live Combat Log Viewer |
| | `qa` / `q` then `a` | Save and return to Character Select |
| **Upgrades Menu** | `1` - `9` | Purchase corresponding stat upgrade |
| **Zones Menu** | `1` - `N` | Travel to unlocked world zone |
| **Pet Companions Menu** | `1` - `6` | Equip or toggle companion pet |
| | `0` | Unequip active companion |
| **Color Themes Menu** | `1` - `4` | Select corresponding color theme |
| | `C` / `Tab` | Cycle to next theme |
| **Statistics & Bestiary** | `1` / `2` | Switch between Bestiary (1) and Player Records (2) |
| | `N` / `P` | Next / Previous page (if multiple pages available) |
