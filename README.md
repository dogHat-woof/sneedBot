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

[![Go Tests](https://img.shields.io/badge/Go-1.27.3+-00ADD8?style=flat&logo=go)](https://golang.org)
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
- **Non-Blocking Background Combat**: Combat encounters run on isolated goroutines using non-blocking buffered channels, keeping the simulation running smoothly even while you browse menus or idle.
- **Realistic Pacing & Early-Game Tension**: Characters start with a realistic 100 HP, 15 Hit, and a methodical 5.00s attack interval, allowing combat logs to trickle in at a deliberate, readable pace.
- **Dynamic Zone Monster Pooling**: Monsters are dynamically selected each encounter from the enemy pool of the player's active zone, supporting monsters belonging to multiple zones.
- **Elemental Sorcery Spellcasting**: Players can equip an active elemental focus (Earth, Fire, Water, Wind) that automatically casts on an independent cooldown interval during combat, delivering direct strike damage, damage over time (DoTs), burst heals, healing over time (HoTs), or temporary stat buffs.
- **Enemy & Boss Spellcasting**: Rare foes and zone bosses cast thematic damage spells with custom combat log callouts. Enemies strictly deal damage and never heal, avoiding stalled or soft-locked encounters.
- **Lifesteal Abilities (Player & Monsters)**: Dynamic lifesteal enables both the player and specific monsters (e.g. Shadow Bat 25%, Sprout Treant 10%, Arena Champion 15%) to siphon health on landed attacks.
- **Double Hit Ability (Player & Monsters)**: Roll double strikes on successful landed attacks to immediately deliver a second independent attack roll within the same combat interval. Scaled via permanent upgrades (capped at 15.0% at Level 99) and featured on monsters (e.g. Dire Wolf 10%, Gladiator 10%, Arena Champion 15%). Visualized in logs with themed `⚔️ DOUBLE!` highlights.
- **Auto-Healer Recovery & Passive Regen**: On defeat, combat pauses while awaiting the Auto-Healer to revive the character before starting the next encounter, streaming live countdown progress every 5 seconds until revival. The Auto-Healer also passively restores health during combat.
- **Critical Strike System**: Roll critical hits based on `CritChance` and deal amplified damage scaled by `CritDamage`. Visualized in logs with themed `⚡ CRIT!` highlights.
- **Unique Victory Theming & Resource Drop Logs**: Combat victories stream celebratory gold-bordered banners and granular `💰 Loot:` notices detailing currency, tickets, and elemental gems gained.
- **Dynamic Action Pipeline**: Extensible handler pipeline supporting basic attacks, damage variance floors, accuracy checks, lifesteal, status effect ticks, and sorcery.
- **Data-Driven Seeds**: Monster, pet companion, and sorcery templates are embedded directly into the binary via JSON seeds.

### 🔮 Elemental Sorcery & Spellbook System (`[U]` Tab 2)
Enter the tabbed **Upgrades Menu** and press `[Tab]` to open the **Sorcery Spellbook**:
- **4 Elemental Magic Schools**: Harness the four primordial elements, each themed with distinct combat mechanics and visual feedback:
  - 🪨 **Earth**: Sustained health regeneration (HoTs) and lingering virulent toxins.
  - 🔥 **Fire**: Raw destructive power featuring direct impact damage paired with residual searing burns (DoTs).
  - 💧 **Water**: Life-giving tidal surges and deep abyssal blessings providing immediate burst healing.
  - 🌪️ **Wind**: Ferocious tempest gales granting temporary surges to attack speed, critical chance, and critical damage multiplier.
- **8 Canonical Sorceries**:
  - 🌿 **Verdant Growth** (Earth): Summons creeping healing vines restoring health over time (60.0s base cooldown, heals 10 HP over 5 ticks at Level 1; scales down to 10.0s cooldown and 500 HP heal at Level 99).
  - 🍃 **Toxic Spores** (Earth): Releases virulent noxious spores dealing 8 Earth damage and afflicting the foe with 12 Poison damage over 4 ticks (12.0s base cooldown; scales down to 5.0s cooldown).
  - 🔥 **Flame Dart** (Fire): Hurls a concentrated firebolt dealing 10 Strike damage + 12 Burn damage over 3 ticks (9.0s base cooldown; scales down to 4.0s cooldown).
  - ☄️ **Pyroclasm** (Fire): Calls down a blazing celestial meteor delivering 24 heavy strike damage + 35 Burn damage over 5 ticks (16.0s base cooldown; scales down to 7.0s cooldown).
  - 🌊 **Tidal Surge** (Water): Surges a crashing wave of enchanted water for an immediate 25 HP burst heal (14.0s base cooldown; scales down to 6.0s cooldown).
  - 💧 **Ocean Embrace** (Water): Channels the immense restorative depth of the sunken abyss for a massive 65 HP burst heal (20.0s base cooldown; scales down to 8.0s cooldown).
  - 💨 **Zephyr Flurry** (Wind): Envelops the hero in brisk swirling winds hastening attack speed by +35.0% for 5s (15.0s base cooldown; scales down to 7.0s cooldown).
  - 🌪️ **Tailwind Surge** (Wind): Rouses ferocious tempest gales granting +15.0% Crit Chance and +35.0% Crit Damage for 6s (18.0s base cooldown; scales down to 8.0s cooldown).
- **Single Active Focus**: Equip exactly 1 sorcery at a time to focus your magical energy in combat. Spells cast automatically on their own independent cooldown tickers during battles.
- **Dynamic Cooldown Scaling (Levels 1–99)**:
  - Each spell possesses an initial cooldown that scales down smoothly with every level upgrade towards its minimum cooldown floor.
  - In combat, the spellcast ticker dynamically resets to the updated cooldown the instant an upgrade is purchased.
- **Elemental Gem Economy**:
  - Slain monsters drop elemental gems (`🪨 Earth`, `🔥 Fire`, `💧 Water`, `🌪️ Wind`) at low rates, with higher drop rates on bosses and Treasure Rats.
  - Each world zone strongly favors **1 or 2** elemental gem schools (~82% of drops) while off-element gems are much rarer:
    - **Prospering Grounds** (`🪨`), **Whispering Grasslands** (`🌪️`), **Dark Forest** (`🪨`), **Gladiator Arena** (`🔥`), **Coral Jungle** (`💧`)
    - **Sunken Dungeon** (`💧 🪨`), **Cosmos Canyon** (`🌪️ 🔥`), **Polar Desert** (`💧 🌪️`), **Susurrous Cave** (`🔥 🌪️`)
    - **Enigmatic Abysm** (`🪨 🔥 💧 🌪️` — prestige endgame zone where bosses favor their own elemental school)
  - The Zones Menu (`[Z]`) displays each zone's prevalent gem emoji(s) right next to its name for clear gem farming.
  - Use gathered gems to unlock spells (costs 25–75 gems) and upgrade them up to Level 99.
- **Modern Responsive Spellbook UI**:
  - Enriched spell rows displaying level completion (`Lvl  0/99` when locked, `Lvl  1/99` when active), status badges (`[ LOCKED ]`, `[ EQUIPPED ]`, `[ READY ]`), active cooldowns (`Cooldown: 16.0s`), and intelligent comma- and word-wrapped multi-line effect summaries that never cut off on narrow displays.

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
- **Zone Gem Affinities & Boss Pity**: Zones feature prevalent gem emoji indicators (`🪨`, `🔥`, `💧`, `🌪️`) next to their names in `[Z]`, Zone Mastery scales rare/boss spawn weights, and a 250-encounter boss pity guarantee ensures steady progression.
- **Active Zone Display & Transitions**: The active zone is displayed front and center on the Game Home dashboard and zone changes trigger announcement events (`Entering <Zone>...`) streamed in combat logs.
- **Weighted Monster Encounters**: Combat selects monsters based on their distinct spawn weights (rarity/appearance chance) within the active zone.

### 📜 Lifetime Statistics & Records Hub (`[S]`)
Enter the dedicated **Statistics & Bestiary Menu** (`[S]`) from the Log Viewer to inspect persistent player records across 4 specialized tabs:
- **Calculated Attributes (Tab 1 / `[T]` - Default Landing Tab)**:
  - Full attribute breakdown calculating total effective stats by combining base values, level progression, permanent upgrades, active pet companion bonuses, and lifetime achievement percentage multipliers.
- **Player Progression Records (Tab 2 / `[R]`)**:
  - Organized into 5 clean, distinct subheaders:
    - **Character**: Hero Name, Current Level, Active Zone, Lifetime Time Played, and **Last Saved** date/timestamp.
    - **Combat**: Total Damage Dealt, Total Enemies Defeated, Total Times Fallen (Deaths), and Encounter K/D Ratio.
    - **Progression**: Current Level XP, XP Required to Next Level, Active Zone Mastery, and Lifetime Total XP Gained.
    - **Records & Completion Rates**:
      - 🏆 **Total Game Completion %**: Calculated as the equal-weighted average (20% each) across all five core game systems:
        - 📖 **Bestiary Discovery Rate** (`X / Y Unique Foes`)
        - 🐾 **Pet Discovery Rate** (`X / Y Pets`)
        - 🔮 **Sorcery Completion Rate** (`X / Y Spell Levels`)
        - 🎖️ **Achievement Completion Rate** (`X / Y Total Ranks`)
        - 🔨 **Upgrade Completion Rate** (`X / Y Upgrades`)
    - **Economy**: Lifetime resource tracking for Iron, Silver, Gold, Tickets (Total Gained vs. Total Spent) and Elemental Gem Pouch totals (Earth, Fire, Water, Wind).
- **Lifetime Achievements (Tab 3 / `[A]`)**:
  - Unlockable progression milestone achievements scaling from **Levels 1 to 99** that confer permanent percentage-based stat increases:
    - ⚔️ **Foe Slayer**: +1% Hit Damage per scaling monster kill threshold.
    - ❤️ **Titan's Vigor**: +1% Maximum Health per scaling experience threshold.
    - 🔨 **Master Artisan**: +0.2% Critical Hit Chance per upgrade milestone.
    - 💥 **Grand Devastator**: +2.0% Critical Strike Damage per damage threshold (up to +200%).
    - ⛏️ **Iron Prospector**, 🪙 **Silver Merchant**, 👑 **Midas Touch**: +0.5% Resource Drops per threshold.
    - 🎟️ **High Roller**: +0.1% Double Hit Chance per ticket redemption milestone.
    - 📖 **Bestiary Scholar**: +0.5% Experience Gain per unique foe discovered.
  - Milestone requirements scale progressively so early levels unlock rapidly while master levels require substantial dedication.
- **Monster Bestiary (Tab 4 / `[B]`)**:
  - Displays unlocked zones and all enemies residing within them along with defeat counts, spawn weights, and monster combat stats (HP, Hit, Interval, Lifesteal).
  - Undiscovered monsters in unlocked zones display as `???` until slain at least once, providing a rewarding completionist challenge.
  - Features real-time Bestiary completion rate tracking (`X / Y discovered (Z.Z%)`).
- **Dynamic Terminal-Height-Aware Pagination**:
  - Automatically calculates available terminal height to dynamically paginate entries, with smooth page navigation (`[N]` Next, `[P]` Previous) preventing text cutoff on smaller displays.
- **Permanent Save Persistence**:
  - Statistics and achievement milestones are embedded into the character save structure and protected against tampering via salted HMAC-SHA256 checksums.

### 💰 Multi-Tiered Resource Economy
Defeating enemies and progressing levels awards currencies and gems paced across zone progression:
- ⛏️ **Iron**: Essential raw material gathered primarily in early zones (Prospering Grounds, Whispering Grasslands) to fund foundational character upgrades (Levels 0–9).
- 🪙 **Silver**: Scaled battle currency introduced in mid-tier zones that drops steadily as players advance into tougher encounters.
- 👑 **Gold**: Valuable rare currency obtained from challenging elite foes in dangerous zones (e.g. Gladiator Arena, Cosmos Canyon).
- 🎟️ **Tickets**: Prestige tokens awarded upon character level ups, used for bonus ticket rolls in the Lucky Casino and Pet Casino.
- 💎 **Elemental Gems** (`🪨 Earth`, `🔥 Fire`, `💧 Water`, `🌪️ Wind`): Elemental catalysts dropped by monsters and Treasure Rats used to unlock and upgrade sorcery spells in the spellbook.

### 📈 Permanent Upgrades & Sorcery Menu (`[U]`)
Enter the dedicated **Upgrades Menu** (`[U]`) to manage character stats and elemental sorcery via two tabs (`[Tab]` to switch):
- **Tab 1: Permanent Upgrades**:
  Spend Iron, Silver, and Gold on core character enhancements:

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

- **Tab 2: Sorcery Spellbook**:
  Unlock, equip, and upgrade 8 elemental spells across Earth, Fire, Water, and Wind using gathered gems.
- **Tiered Cost Curve**:
  Costs scale organically across 5 idle progression tiers:
  - **Tier 1 (Lvl 0–9)**: Pure Iron curve (`5` to `194` Iron).
  - **Tier 2 (Lvl 10–24)**: High Iron + initial Silver (`238` Iron, `5` Silver $\to$ `1,400` Iron, `33` Silver).
  - **Tier 3 (Lvl 25–49)**: Heavy Iron + scaling Silver (`1,565` Iron, `50` Silver $\to$ `6,125` Iron, `1,490` Silver).
  - **Tier 4 (Lvl 50–78)**: Iron < Silver < Gold scaling (`6,640` Iron, `8,986` Silver, `9,728` Gold $\to$ `10,560` Iron, `19,066` Silver, `22,608` Gold).
  - **Tier 5 (Lvl 79–98, Final 20%)**: Exponential endgame curve (`11,616` Iron, `21,354` Silver, `25,773` Gold $\to$ `71,042` Iron, `183,916` Silver, `310,713` Gold — no Tickets required).
- **Responsive Box Layout**:
  Modern framed box design with selection cursor `►`, keyboard navigation (`↑`/`↓`, `→` / `1`–`9`), and dynamic column tiering that guarantees cost requirements and buy buttons never cut off on narrow terminal widths.

### 🐾 Pet Companion System
Enter the dedicated **Pet Companions Menu** (`[P]`) from any screen to equip companions, upgrade companion stats (`[Tab]`), and roll Companion Tickets:
- **Companion Stat Upgrades (`[P]` Tab 2)**: Spend **Companion Crystals (`💎`)** dropped by defeated foes to permanently empower 7 core companion stats up to Level 99, plus roll tickets in the embedded Pet Casino.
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

### 🎛️ Clash Visualizer & Live Combat Spectrum (`[V]`)
Press `[V]` from the battle logs or covert top monitor to open the **Clash Visualizer**, a full-screen combat wave and audio-spectrum visualizer:
- **Competing Combat Waves**: Hero (`🗡️ Left ──►`), Companion Pet (`🐾 Mid-Left ──►`), and Enemy (`◄── 👹 Right`) attacks, critical strikes, and elemental spells launch traveling wave pulses that collide in the center Clash Zone.
- **Customizable Visual Modes (`[M]`)**:
  - 📊 **Full Bars**: Classic competing spectrum bars filling from the floor up to the wave crest.
  - 📈 **Top Line**: Oscilloscope-style floating wave crest line without solid bar fill underneath.
  - 🎚️ **Peak-Hold EQ**: Hi-fi equalizer bars with floating peak-hold caps that hang at the crest and slowly drift down.
  - 🔊 **Mirrored Wave**: Symmetric synthwave audio waveform expanding both upward and downward from the center axis.
- **Glyph Styles (`[G]`) & Wave Speeds (`[S]`)**: Cycle between `█ Spectrum Bars`, `─ Thin Synth`, `• Matrix Dots`, and `░ Neon Shaded` glyph palettes, plus `⚡ Normal`, `🌊 Chill`, and `🔥 Hyper` wave sensitivity presets.
- **Color Legend & Magic Schools**: Displays a theme-synced color key across all 12 combat event types and elemental magic schools, with `[R]` to reset active waves and counters.
- **Modular Visualizer Card**: Also renders live inside the Combat Log Viewer (`[C]` Tab 3) using your selected Visual Mode, Glyph Style, and Wave Speed.

### ⚙️ Game Configuration & Customization (`[C]`)
Enter the dedicated **Configuration Menu** (`[C]`) to personalize the interface and customize combat feedback across 3 tabs:
- **Color Themes (Tab 1 / `[C]`)**:
  - Choose between 8 expertly crafted 21-color themes with real-time visual swatches and instant palette switching.
  - Supports direct numeric hotkeys (`1`–`8`), quick theme cycling (`C`), **Animated Color Wave** toggling (`A` — controls the iterating color wave across menu headers, dividers, and the `"Waiting for input..."` idle prompt, persisted per character), and tab switching (`F` for Filters, `B` for Blocks).
  - Terminal-height-aware compact view automatically condenses descriptions on screens smaller than 34 lines.
- **Live Log Filters (Tab 2 / `[F]`)**:
  - Granular control over the live combat log stream. Toggle individual event categories on/off (`1`–`7`) or reset all to defaults (`8`):
    - `1`: **Autosave Logs** (toggles periodic background save notices; current save timestamp always visible in Player Records)
    - `2`: **Enemy Attack Logs** (monster strikes, damage taken, monster misses)
    - `3`: **Companion Pet Logs** (pet battle attacks, crits, pet level-up notices)
    - `4`: **Player Attack Logs** (player strikes, critical hits, double hits, misses)
    - `5`: **Rewards & Drops** (encounter victories, ticket drops, zone level-up notices)
    - `6`: **Resource Gain Logs** (loot dropped from defeats: Iron, Silver, Gold, Tickets & Gems)
    - `7`: **System & Recovery** (Auto-Healer passive HP regeneration ticks and revival countdowns)
- **Modular Log Viewer Blocks (Tab 3 / `[B]`)**:
  - Customize, toggle on/off, and reorder the 9 modular data blocks stacked in the Live Combat Log Viewer.
  - Interactive ordering & controls: support both mouse clicking (on block rows, toggle badges, up/down buttons, layout mode button) and keyboard controls (`1`–`9` toggle, `j`/`k`/arrows to select, `u`/`d` or `+`/`-` or `[`/`]` to move, `m` to cycle layout mode between Auto and Stacked, `e` to toggle terminal emoji cell width, `r` to reset to defaults).
  - Live sample stack preview showing real-time paired or stacked card layout.

### 🖥️ Custom Terminal UI & Modular Layout Engine
- **Modular Stacked Log Viewer**: The central Live Combat Log Viewer features customizable, stackable data blocks:
  - 📊 **Vitality & Combat Bars**: Player HP bar with color-coded safety thresholds, Player XP gauge to next level, and active enemy HP bar with name and status.
  - 🗺️ **Current Location**: Active world zone, level requirement, Zone Mastery level, mastery XP gauge, and active XP/loot drop percentage buff.
  - ⚔️ **Live Combat Stats**: Real-time attack damage, attack interval / attack speed, critical strike chance, critical damage multiplier, double hit chance, and current active temporary spell buffs with live countdowns.
  - 🔮 **Equipped Sorcery & Magic**: Currently equipped elemental spell, level (`Lvl X/99`), cooldown interval, spell combat effect summary, and progress towards the next closest spell unlock or level upgrade.
  - 💥 **Clash Visualizer**: Real-time competing waveform visualizer displaying color-coded event pulses and center clash ripples between Hero, Pet, and Enemy.
  - 📜 **Live Combat Logs**: Real-time combat actions, hits, crits, double hits, loot drops, and celebratory level-ups.
  - 🏆 **Closest Achievements**: Top closest achievements to their next milestone, featuring percentage progress gauges and target levels.
  - ⏱️ **Session Overview**: Current play session metrics including duration, enemies defeated, player falls, session resource gains (Iron, Silver, Gold, Tickets), and session XP gained (+ pet name and companion status).
  - 💰 **Total Resources**: Inventory totals for Iron, Silver, Gold, Tickets, and Elemental Gems (`🪨`, `🔥`, `💧`, `🌪️`).
  - ⚡ **Closest Upgrade**: The nearest permanent character stat upgrade to purchase with progress gauge and readiness indicator.
- **Responsive Adaptive Layout Engine**:
  - **Wide Displays ($\ge 78$ columns)**: Compact cards automatically pair side-by-side in dual columns to maximize horizontal density, while full-width blocks (like Live Combat Logs) span the entire screen width.
  - **Narrow Displays ($< 78$ columns)**: Cards automatically stack 1-on-1 vertically with visual truncation to eliminate horizontal wrapping or line overflow.
  - **Dynamic Height Budgeting**: Combat logs dynamically absorb remaining terminal height to maximize history while preserving framed block borders and terminal bounds.
  - **Layout Modes**: Easily switch between **Auto** (side-by-side when wide) and **Stacked** (always 1-on-1) via keyboard (`M`) or mouse click.
- **SGR Mouse & Raw Keyboard Input**: Full terminal mouse click tracking (clicking tabs, block rows, movement buttons, and toggles) alongside single-keystroke responsiveness without waiting for Enter.
- **Hub-and-Spoke Navigation**: The live combat Log Viewer (`[L]`) serves as the central game hub. Pressing `[Esc]` consistently returns players to the Log Viewer from any screen.
- **Isolated Modal Menus**: Specialized views (`Stats [S]`, `Configuration [C]`, and `Help [H]`) are isolated modal screens that must be exited via `[Esc]` back to the base Log Viewer, keeping menus clean and uncluttered.
- **Responsive Paginated Help Guide (`[H]`)**: Interactive guide with automatic word wrapping and height-aware pagination (`[N]` Next, `[P]` Previous) to prevent text truncation on narrow or short terminal windows.
- **Differential Screen Renderer**: Compares frame buffers and redraws only modified lines via ANSI escape sequences (`\033[H`, `\033[K`), eliminating terminal flicker.
- **Responsive Status & Currency Bar**:
  - Dynamically packs character stats (Level, HP, XP to next level), resource badges, and elemental gem counts into balanced rows.
  - Automatically wraps badges onto additional centered lines in narrow terminals (e.g. 80-column or split panes) without cutting off text.
  - Reusable across **Game Home**, **Upgrades Menu**, **Zones Menu**, **Theme Menu**, **Help Menu**, and the **Log Viewer**.
- **High-Performance Theming Engine**:
  - 8 distinct 21-color palettes:
    - 🌸 **Pastel**: Soft, gentle candy tones with clean contrast
    - ⚡ **Neon**: Vibrant high-contrast electric cyberpunk palette
    - ☕ **Catppuccin**: Soothing pastel-mocha palette for night owls
    - 🌃 **Tokyo Night**: Dark cyberpunk neon nocturne inspired by Tokyo
    - 🍂 **Gruvbox**: Warm retro groove aesthetic with earthy autumn tones
    - 🌊 **Gotham**: Moody deep oceanic night palette with icy accents
    - 🐼 **Panda**: Sleek modern dark theme with vivid mint and candy hues
    - ⬛ **Grayscale**: Minimalist high-contrast monochrome terminal style
  - **Zero-Allocation Palette Registry**: Table-driven architecture with pre-cached immutable base themes and compile-time bounds-checked `RGB [3]int` arrays. Generates swatches in 18ns with zero heap allocations and instantiates shallow-copied themes in sub-microsecond time.
  - Per-character save persistence and CLI flag configurability (`-theme <name>`) with alias support (`gruv`, `mocha`, `tokyo`, `pandasyntax`, `mono`, `monochrome`, `grey`, `gray`).
- **Live Streamed Log Viewer**: Connects directly to the game's in-memory ring buffer to stream live combat ticks, heals, and victory outcomes.

### 💾 Safe Atomic Persistence & Tamper Protection
- **Naturally Growing Save Slots**: Displays 3 initial save slots and naturally expands as more characters are created, with live previews and character deletion.
- **Animated `sneedBot` Logo & Idle Prompt**: The `sneedBot` ASCII logo on the main Character Select screen and the bottom `"Waiting for input..."` prompt across menus feature a smooth iterating color wave (toggleable in-game via `[C]` -> `[A]`).
- **Customizable Save Directory**: Saves default to `~/.local/share/sneedBot/saves` on macOS and Linux, with Tab path autocomplete when switching directories (`[O] Dir`) and CLI flag support (`--save-dir <path>` / `-s <path>`).
- **Zero-Corruption Atomic Writes**: Writes through temporary files (`.tmp` $\to$ `.bak` $\to$ `.json`) with clean shutdown hooks.
- **Tamper-Evident HMAC Checksums**: Protects save files against manual text edits (altering gold, silver, levels, or stats) using salted HMAC-SHA256 verification on load and scan.
- **Background Autosave**: Automatically persists character state and accumulated playtime every 5 seconds. Save status timestamp is continuously tracked in Player Records.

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
│       ├── pet.json        # Pet companion templates, attack speeds, and buffs
│       └── sorcery.json    # Elemental spell templates, cooldowns, and costs
└── pkg/
    ├── bootstrap/          # Seed caching and registry initialization
    ├── combat/             # Combat session, action pipeline, and damage math
    ├── enemy/              # Immutable enemy templates and runtime instances
    ├── game/               # Background managers (auto-combat, auto-save, regen, logs)
    ├── pet/                # Pet models, cache, progression curves, and snapshots
    ├── player/             # Thread-safe Player actor, upgrades, and progression curves
    ├── renderer/           # Double-buffered differential terminal rendering
    ├── save/               # Atomic slot persistence, backup, and peek scanning
    ├── sorcery/            # Elemental magic system, spell cache, and scaling
    ├── ui/                 # Menus, responsive badge wrapping, and theme formatting
    └── zone/               # Game world zones and identifiers
```

---

## Building & Running

### Requirements
- **Go 1.27.3+** (utilizes standard library `math/rand/v2`)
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
make run ARGS="-theme gruvbox"
make run ARGS="-theme panda"
make run ARGS="-save-dir ~/OneDrive/sneed_saves"
./bin/sneedBot -theme grayscale
./bin/sneedBot -save-dir ~/OneDrive/sneed_saves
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
| **Hub Navigation** | `L` | Switch to Live Combat Log Viewer (Central Hub) |
| | `U` | Switch to Upgrades & Sorcery Menu |
| | `Z` | Switch to World Zones Menu |
| | `S` | Open Lifetime Statistics & Records Hub (Modal) |
| | `P` | Switch to Pet Companions Menu |
| | `C` | Open Game Configuration & Themes (Modal) |
| | `H` / `?` | Open Game Guide & Navigation Help (Modal) |
| | `T` | Toggle Covert Top Disguise |
| | `Esc` | Universal return to Live Combat Log Viewer |
| | `qa` / `q` then `a` | Save character and return to Character Select |
| **Upgrades & Sorcery** | `Tab` | Switch between Permanent Upgrades (Tab 1) and Sorcery Spellbook (Tab 2) |
| | `↑` / `↓` | Select upgrade or spell row |
| | `→` / `1` - `9` | Buy selected / numbered upgrade (Tab 1) |
| | `R` | Spend 1 Ticket for bonus upgrade roll (Tab 1) |
| | `Enter` / `→` | Equip / Unequip / Unlock selected spell (Tab 2) |
| | `1` - `8` | Select spell 1–8 directly (Tab 2) |
| | `U` | Upgrade selected spell with elemental gems (Tab 2) |
| | `Esc` | Back to Live Combat Log Viewer |
| **Zones Menu** | `1` - `N` | Travel to unlocked world zone |
| **Pet Companions Menu** | `1` - `6` | Equip or toggle companion pet |
| | `0` | Unequip active companion |
| **Configuration Menu** | `C` | Switch to Color Themes (Tab 1) / Cycle theme |
| | `F` | Switch to Log Filters (Tab 2) |
| | `B` | Switch to Layout Blocks (Tab 3) |
| | `1` - `8` | Directly select color theme (Tab 1) |
| | `1` - `7` | Toggle individual log streams (Tab 2) |
| | `8` | Reset log stream filters to defaults (Tab 2) |
| | `1` - `5` | Toggle block on / off (Tab 3) |
| | `j` / `k` or `↑` / `↓` | Select layout block cursor (Tab 3) |
| | `u` / `d` or `+` / `-` | Move selected block up / down (Tab 3) |
| | `M` | Cycle Layout Mode between Auto and Stacked (Tab 3) |
| | `R` | Reset layout blocks to default stack (Tab 3) |
| | Left Mouse Click | Click tabs, block rows, toggles, or move buttons |
| | `Esc` | Exit configuration and return to Log Viewer |
| **Statistics & Bestiary** | `1` / `T` | Switch to Calculated Attributes (Tab 1 - Default) |
| | `2` / `R` | Switch to Player Records (Tab 2) |
| | `3` / `A` | Switch to Lifetime Achievements (Tab 3) |
| | `4` / `B` | Switch to Monster Bestiary (Tab 4) |
| | `P` | Open Pet Companions Menu |
| | `N` / `P` | Next / Previous page (if multiple pages available) |
| | `Esc` | Exit statistics and return to Log Viewer |
| **Help Menu** | `N` / `P` | Next / Previous page |
| | `Esc` | Exit help and return to Log Viewer |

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
