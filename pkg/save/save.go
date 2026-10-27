// Package save provides atomic save slot persistence, automated backup handling,
// save slot metadata previewing, and salted HMAC-SHA256 checksum verification for anti-tamper security.
package save

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"sneeder/pkg/bootstrap"
	"sneeder/pkg/pet"
	"sneeder/pkg/player"
	"sneeder/pkg/sorcery"
)

// MinSaveSlots is the default baseline number of save slots shown to the player.
const MinSaveSlots = 3

// MaxSaveSlots is retained for backwards compatibility with tests and callers.
const MaxSaveSlots = MinSaveSlots

// DefaultSaveSalt is the secret salt used for HMAC-SHA256 checksum generation.
const DefaultSaveSalt = "sneedBot_s00per_s3cr3t_s@lt_v1"

// SaveSlotPreview contains preview summary information for a character slot.
type SaveSlotPreview struct {
	Slot          int
	Exists        bool
	IsCorrupt     bool
	IsLocked      bool
	LockPID       int
	HasBackup     bool
	Name          string
	Level         int64
	Silver        int64
	CompletionPct float64
	TimePlayed    time.Duration
}

var (
	gameDataCache *bootstrap.GameData
	gameDataMu    sync.Mutex
)

func getGameData() *bootstrap.GameData {
	gameDataMu.Lock()
	defer gameDataMu.Unlock()
	if gameDataCache != nil {
		return gameDataCache
	}
	gd, err := bootstrap.InitGameData()
	if err == nil {
		gameDataCache = gd
	}
	return gameDataCache
}

func computeSaveCompletion(sd player.SaveData) float64 {
	gd := getGameData()
	var enemyCount int
	var allPets []*pet.Pet
	var allSpells []*sorcery.Spell
	if gd != nil {
		if gd.Enemies != nil {
			enemyCount = len(gd.Enemies.All())
		}
		if gd.Pets != nil {
			allPets = gd.Pets.All()
		}
		if gd.Sorceries != nil {
			allSpells = gd.Sorceries.All()
		}
	}
	return player.CalculateSaveDataCompletion(sd, enemyCount, allPets, allSpells)
}

// SaveFile wraps the player save payload with a tamper-evident checksum.
type SaveFile struct {
	player.SaveData
	Checksum string `json:"checksum"`
}

// Manager orchestrates disk persistence, atomic writes, backups, and checksum validation.
type Manager struct {
	SaveDir string
	Salt    string
}

// NewManager creates a save manager targeting the specified directory.
func NewManager(saveDir string) *Manager {
	return &Manager{
		SaveDir: saveDir,
		Salt:    DefaultSaveSalt,
	}
}

func (m *Manager) getSalt() []byte {
	if m.Salt != "" {
		return []byte(m.Salt)
	}
	return []byte(DefaultSaveSalt)
}

// ComputeChecksum calculates an HMAC-SHA256 checksum over the serialized SaveData payload.
func (m *Manager) ComputeChecksum(data player.SaveData) (string, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	h := hmac.New(sha256.New, m.getSalt())
	h.Write(raw)
	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifyChecksum validates that the provided checksum matches the computed HMAC-SHA256 for the data.
func (m *Manager) VerifyChecksum(data player.SaveData, checksum string) bool {
	if checksum == "" {
		return false
	}
	expected, err := m.ComputeChecksum(data)
	if err != nil {
		return false
	}
	return hmac.Equal([]byte(checksum), []byte(expected))
}

func (m *Manager) GetSavePath(slot int) string {
	return filepath.Join(m.SaveDir, fmt.Sprintf("save_slot_%d.json", slot))
}

// GetLockPath returns the lockfile path for the specified slot.
func (m *Manager) GetLockPath(slot int) string {
	return filepath.Join(m.SaveDir, fmt.Sprintf("save_slot_%d.lock", slot))
}

// LockSlot acquires an exclusive advisory lock on the designated save slot.
func (m *Manager) LockSlot(slot int) (*FileLock, error) {
	return AcquireFileLock(m.GetLockPath(slot))
}

// IsSlotLocked checks if the designated save slot is locked by another process.
func (m *Manager) IsSlotLocked(slot int) (bool, int) {
	locked, pid := CheckFileLocked(m.GetLockPath(slot))
	if locked && pid == os.Getpid() {
		return false, 0
	}
	return locked, pid
}

// GetInstanceLockPath returns the path to the directory-level single-instance lockfile.
func (m *Manager) GetInstanceLockPath() string {
	return filepath.Join(m.SaveDir, ".instance.lock")
}

// LockInstance acquires a single-instance advisory lock for the entire save directory.
func (m *Manager) LockInstance() (*FileLock, error) {
	return AcquireFileLock(m.GetInstanceLockPath())
}

// HighestSlot scans the save directory and returns the highest occupied slot number found on disk.
func (m *Manager) HighestSlot() int {
	if m == nil || m.SaveDir == "" {
		return 0
	}
	entries, err := os.ReadDir(m.SaveDir)
	if err != nil {
		return 0
	}
	maxSlot := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		var slot int
		if n, _ := fmt.Sscanf(name, "save_slot_%d.json", &slot); n == 1 && slot > 0 {
			if slot > maxSlot {
				maxSlot = slot
			}
		} else if n, _ := fmt.Sscanf(name, "save_slot_%d.lock", &slot); n == 1 && slot > 0 {
			if slot > maxSlot {
				maxSlot = slot
			}
		} else if n, _ := fmt.Sscanf(name, "save_slot_%d.json.bak", &slot); n == 1 && slot > 0 {
			if slot > maxSlot {
				maxSlot = slot
			}
		}
	}
	return maxSlot
}

// ScanSaveSlots inspects the save directory and returns preview summaries for all active slots.
// It displays at least MinSaveSlots (3) slots, and dynamically expands to highestSlot + 1
// as the player creates more characters so an empty creation slot is always naturally available.
func (m *Manager) ScanSaveSlots() []SaveSlotPreview {
	highest := m.HighestSlot()
	numSlots := MinSaveSlots
	if highest >= MinSaveSlots {
		numSlots = highest + 1
	}

	previews := make([]SaveSlotPreview, 0, numSlots)

	for slot := 1; slot <= numSlots; slot++ {
		targetPath := m.GetSavePath(slot)
		isLocked, lockPID := m.IsSlotLocked(slot)

		data, err := os.ReadFile(targetPath)
		if os.IsNotExist(err) {
			// Check if a valid backup exists even if primary is missing
			bakData, bakErr := os.ReadFile(targetPath + ".bak")
			if bakErr == nil {
				var sf SaveFile
				if jsonErr := json.Unmarshal(bakData, &sf); jsonErr == nil && sf.Checksum != "" && m.VerifyChecksum(sf.SaveData, sf.Checksum) {
					compPct := computeSaveCompletion(sf.SaveData)
					previews = append(previews, SaveSlotPreview{
						Slot:          slot,
						Exists:        true,
						IsLocked:      isLocked,
						LockPID:       lockPID,
						HasBackup:     true,
						Name:          sf.Base.Name,
						Level:         sf.Stats.Level,
						Silver:        sf.Resources.Silver,
						CompletionPct: compPct,
						TimePlayed:    sf.Metadata.TimePlayed,
					})
					continue
				}
			}

			previews = append(previews, SaveSlotPreview{
				Slot:     slot,
				Exists:   false,
				IsLocked: isLocked,
				LockPID:  lockPID,
			})
			continue
		} else if err != nil {
			previews = append(previews, SaveSlotPreview{
				Slot:      slot,
				Exists:    true,
				IsCorrupt: true,
				IsLocked:  isLocked,
				LockPID:   lockPID,
			})
			continue
		}

		var sf SaveFile
		if err := json.Unmarshal(data, &sf); err != nil || sf.Checksum == "" || !m.VerifyChecksum(sf.SaveData, sf.Checksum) {
			// Primary is corrupt or tampered: check if backup is valid!
			bakData, bakErr := os.ReadFile(targetPath + ".bak")
			if bakErr == nil {
				var bakSf SaveFile
				if bakJsonErr := json.Unmarshal(bakData, &bakSf); bakJsonErr == nil && bakSf.Checksum != "" && m.VerifyChecksum(bakSf.SaveData, bakSf.Checksum) {
					compPct := computeSaveCompletion(bakSf.SaveData)
					previews = append(previews, SaveSlotPreview{
						Slot:          slot,
						Exists:        true,
						IsCorrupt:     false,
						IsLocked:      isLocked,
						LockPID:       lockPID,
						HasBackup:     true,
						Name:          bakSf.Base.Name,
						Level:         bakSf.Stats.Level,
						Silver:        bakSf.Resources.Silver,
						CompletionPct: compPct,
						TimePlayed:    bakSf.Metadata.TimePlayed,
					})
					continue
				}
			}

			previews = append(previews, SaveSlotPreview{
				Slot:      slot,
				Exists:    true,
				IsCorrupt: true,
				IsLocked:  isLocked,
				LockPID:   lockPID,
			})
			continue
		}

		compPct := computeSaveCompletion(sf.SaveData)
		previews = append(previews, SaveSlotPreview{
			Slot:          slot,
			Exists:        true,
			IsLocked:      isLocked,
			LockPID:       lockPID,
			Name:          sf.Base.Name,
			Level:         sf.Stats.Level,
			Silver:        sf.Resources.Silver,
			CompletionPct: compPct,
			TimePlayed:    sf.Metadata.TimePlayed,
		})
	}

	return previews
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	tmpDst := dst + ".tmp"
	out, err := os.OpenFile(tmpDst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmpDst)
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		_ = os.Remove(tmpDst)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpDst)
		return err
	}
	return os.Rename(tmpDst, dst)
}

func (m *Manager) SaveAtomic(slot int, p *player.Player) error {
	p.SetLastSaved(time.Now())
	saveData := p.SaveData()

	checksum, err := m.ComputeChecksum(saveData)
	if err != nil {
		return fmt.Errorf("failed to compute save checksum: %w", err)
	}

	sf := SaveFile{
		SaveData: saveData,
		Checksum: checksum,
	}

	data, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return fmt.Errorf("json marshalling failed: %w", err)
	}

	if err := os.MkdirAll(m.SaveDir, 0o755); err != nil {
		return fmt.Errorf("failed creating save directory: %w", err)
	}

	targetPath := m.GetSavePath(slot)
	bakFile := targetPath + ".bak"

	// Create unique temporary file in the target directory to avoid cross-process collisions
	tmpFile := filepath.Join(m.SaveDir, fmt.Sprintf(".save_slot_%d_%d_%d.tmp", slot, os.Getpid(), time.Now().UnixNano()))
	defer func() {
		_ = os.Remove(tmpFile)
	}()

	f, err := os.OpenFile(tmpFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("failed creating temp save file: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("failed writing temp save file: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("failed syncing temp save file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("failed closing temp save file: %w", err)
	}

	// Preserve existing targetPath as backup without creating an unlinked gap
	if _, err := os.Stat(targetPath); err == nil {
		_ = copyFile(targetPath, bakFile)
	}

	// Atomically replace targetPath with new save payload
	if err := os.Rename(tmpFile, targetPath); err != nil {
		return fmt.Errorf("failed promoting temp save file: %w", err)
	}

	return nil
}

func (m *Manager) parseAndVerifySave(data []byte) (*player.Player, error) {
	var sf SaveFile
	if err := json.Unmarshal(data, &sf); err != nil {
		return nil, fmt.Errorf("corrupt save file format: %w", err)
	}

	if sf.Checksum == "" {
		return nil, fmt.Errorf("missing checksum")
	}

	if !m.VerifyChecksum(sf.SaveData, sf.Checksum) {
		return nil, fmt.Errorf("checksum mismatch")
	}

	return player.NewPlayerFromSave(sf.SaveData), nil
}

func (m *Manager) LoadFromFile(slot int) (*player.Player, error) {
	targetPath := m.GetSavePath(slot)

	data, err := os.ReadFile(targetPath)
	if err == nil {
		p, parseErr := m.parseAndVerifySave(data)
		if parseErr == nil {
			return p, nil
		}
	}

	// Primary load failed or file missing/corrupt: attempt automatic recovery from backup (.bak)!
	bakPath := targetPath + ".bak"
	bakData, bakErr := os.ReadFile(bakPath)
	if bakErr == nil {
		p, bakParseErr := m.parseAndVerifySave(bakData)
		if bakParseErr == nil {
			// Successfully recovered from backup! Auto-restore to primary save file
			_ = m.SaveAtomic(slot, p)
			return p, nil
		}
	}

	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("tampered or corrupt save file in slot %d: no valid backup available", slot)
}

func (m *Manager) DeleteSave(slot int) error {
	targetPath := m.GetSavePath(slot)
	_ = os.Remove(targetPath + ".bak")
	_ = os.Remove(m.GetLockPath(slot))
	return os.Remove(targetPath)
}
