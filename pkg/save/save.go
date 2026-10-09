// Package save provides atomic save slot persistence, automated backup handling,
// save slot metadata previewing, and salted HMAC-SHA256 checksum verification for anti-tamper security.
package save

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"sneeder/pkg/player"
)

// MaxSaveSlots is the maximum number of character save files supported.
const MaxSaveSlots = 3

// DefaultSaveSalt is the secret salt used for HMAC-SHA256 checksum generation.
const DefaultSaveSalt = "sneedBot_s00per_s3cr3t_s@lt_v1"

// SaveSlotPreview contains preview summary information for a character slot.
type SaveSlotPreview struct {
	Slot       int
	Exists     bool
	IsCorrupt  bool
	Name       string
	Level      int64
	Silver     int64
	TimePlayed time.Duration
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

func (m *Manager) ScanSaveSlots() []SaveSlotPreview {
	previews := make([]SaveSlotPreview, 0, MaxSaveSlots)

	for slot := 1; slot <= MaxSaveSlots; slot++ {
		targetPath := m.GetSavePath(slot)

		data, err := os.ReadFile(targetPath)
		if os.IsNotExist(err) {
			previews = append(previews, SaveSlotPreview{
				Slot:   slot,
				Exists: false,
			})
			continue
		} else if err != nil {
			previews = append(previews, SaveSlotPreview{
				Slot:      slot,
				Exists:    true,
				IsCorrupt: true,
			})
			continue
		}

		var sf SaveFile
		if err := json.Unmarshal(data, &sf); err != nil {
			previews = append(previews, SaveSlotPreview{
				Slot:      slot,
				Exists:    true,
				IsCorrupt: true,
			})
			continue
		}

		if sf.Checksum == "" || !m.VerifyChecksum(sf.SaveData, sf.Checksum) {
			previews = append(previews, SaveSlotPreview{
				Slot:      slot,
				Exists:    true,
				IsCorrupt: true,
			})
			continue
		}

		previews = append(previews, SaveSlotPreview{
			Slot:       slot,
			Exists:     true,
			Name:       sf.Base.Name,
			Level:      sf.Stats.Level,
			Silver:     sf.Resources.Silver,
			TimePlayed: sf.Metadata.TimePlayed,
		})
	}

	return previews
}

func (m *Manager) SaveAtomic(slot int, p *player.Player) error {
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

	targetPath := m.GetSavePath(slot)
	tmpFile := targetPath + ".tmp"
	bakFile := targetPath + ".bak"

	if err := os.WriteFile(tmpFile, data, 0o644); err != nil {
		return fmt.Errorf("failed writing temp save file: %w", err)
	}

	_ = os.Remove(bakFile)

	if _, err := os.Stat(targetPath); err == nil {
		_ = os.Rename(targetPath, bakFile)
	}

	if err := os.Rename(tmpFile, targetPath); err != nil {
		return fmt.Errorf("failed promoting temp save file: %w", err)
	}

	return nil
}

func (m *Manager) LoadFromFile(slot int) (*player.Player, error) {
	targetPath := m.GetSavePath(slot)

	data, err := os.ReadFile(targetPath)
	if err != nil {
		return nil, err
	}

	var sf SaveFile
	if err := json.Unmarshal(data, &sf); err != nil {
		return nil, fmt.Errorf("corrupt save file format: %w", err)
	}

	if sf.Checksum == "" {
		return nil, fmt.Errorf("tampered or corrupt save file in slot %d: missing checksum", slot)
	}

	if !m.VerifyChecksum(sf.SaveData, sf.Checksum) {
		return nil, fmt.Errorf("tampered or corrupt save file in slot %d: checksum mismatch", slot)
	}

	return player.NewPlayerFromSave(sf.SaveData), nil
}

func (m *Manager) DeleteSave(slot int) error {
	targetPath := m.GetSavePath(slot)
	_ = os.Remove(targetPath + ".bak")
	return os.Remove(targetPath)
}
